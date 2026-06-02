package eventbus

import (
	"container/heap"
	"sync"
	"time"
)

type EventID [16]byte

type Event struct {
	ID        EventID
	Source    string
	Type      string
	Priority  int
	Timestamp time.Time
	Payload   interface{}
	ParentID  *EventID
}

type Subscription struct {
	ID      uint64
	source  string
	handler func(Event)
	ch      chan Event
	bus     *bus
}

func (s Subscription) Unsubscribe() {
	s.bus.unsubscribe(s)
}

type priorityQueue []*Event

func (pq priorityQueue) Len() int { return len(pq) }

func (pq priorityQueue) Less(i, j int) bool {
	return pq[i].Priority > pq[j].Priority
}

func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *priorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*Event))
}

func (pq *priorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*pq = old[0 : n-1]
	return item
}

type Bus interface {
	Publish(event Event)
	Subscribe(source string, handler func(Event)) Subscription
	Unsubscribe(sub Subscription)
	Close()
	DLQDepth() int
}

type bus struct {
	mu           sync.RWMutex
	subscribers  map[string][]*Subscription
	subIDCounter uint64
	dlq          []Event
	dlqMu        sync.Mutex
	pq           priorityQueue
	pqMu         sync.Mutex
	pqNotify     chan struct{}
	closed       chan struct{}
	wg           sync.WaitGroup
}

type Config struct {
	SubscriberBufferSize int
	DLQLimit             int
}

func DefaultConfig() Config {
	return Config{
		SubscriberBufferSize: 100,
		DLQLimit:             10000,
	}
}

func New(cfg Config) Bus {
	b := &bus{
		subscribers: make(map[string][]*Subscription),
		dlq:         make([]Event, 0, cfg.DLQLimit),
		pq:          make(priorityQueue, 0, 64),
		pqNotify:    make(chan struct{}, 1),
		closed:      make(chan struct{}),
	}
	heap.Init(&b.pq)
	b.wg.Add(1)
	go b.priorityProcessor()
	return b
}

func (b *bus) Publish(event Event) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	b.pqMu.Lock()
	e := event
	heap.Push(&b.pq, &e)
	b.pqMu.Unlock()

	select {
	case b.pqNotify <- struct{}{}:
	default:
	}
}

func (b *bus) Subscribe(source string, handler func(Event)) Subscription {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.subIDCounter++
	sub := Subscription{
		ID:      b.subIDCounter,
		source:  source,
		handler: handler,
		ch:      make(chan Event, 100),
		bus:     b,
	}

	b.subscribers[source] = append(b.subscribers[source], &sub)

	b.wg.Add(1)
	go b.subscriptionProcessor(&sub)

	return sub
}

func (b *bus) Unsubscribe(sub Subscription) {
	b.unsubscribe(sub)
}

func (b *bus) unsubscribe(sub Subscription) {
	b.mu.Lock()
	defer b.mu.Unlock()

	subs := b.subscribers[sub.source]
	for i, s := range subs {
		if s.ID == sub.ID {
			b.subscribers[sub.source] = append(subs[:i], subs[i+1:]...)
			close(s.ch)
			return
		}
	}
	if subs, ok := b.subscribers["*"]; ok {
		for i, s := range subs {
			if s.ID == sub.ID {
				b.subscribers["*"] = append(subs[:i], subs[i+1:]...)
				close(s.ch)
				return
			}
		}
	}
}

func (b *bus) Close() {
	close(b.closed)
	b.wg.Wait()
}

func (b *bus) DLQDepth() int {
	b.dlqMu.Lock()
	defer b.dlqMu.Unlock()
	return len(b.dlq)
}

func (b *bus) subscriptionProcessor(sub *Subscription) {
	defer b.wg.Done()
	for {
		select {
		case event, ok := <-sub.ch:
			if !ok {
				return
			}
			sub.handler(event)
		case <-b.closed:
			return
		}
	}
}

func (b *bus) priorityProcessor() {
	defer b.wg.Done()
	for {
		select {
		case <-b.pqNotify:
			b.processPriorityQueue()
		case <-b.closed:
			return
		}
	}
}

func (b *bus) processPriorityQueue() {
	for {
		b.pqMu.Lock()
		if b.pq.Len() == 0 {
			b.pqMu.Unlock()
			return
		}
		event := heap.Pop(&b.pq).(*Event)
		b.pqMu.Unlock()

		b.mu.RLock()
		subs := b.subscribers[event.Source]
		globalSubs := b.subscribers["*"]
		combined := make([]*Subscription, 0, len(subs)+len(globalSubs))
		combined = append(combined, subs...)
		combined = append(combined, globalSubs...)
		b.mu.RUnlock()

		for _, sub := range combined {
			select {
			case sub.ch <- *event:
			default:
				b.dlqMu.Lock()
				if len(b.dlq) < cap(b.dlq) {
					b.dlq = append(b.dlq, *event)
				}
				b.dlqMu.Unlock()
			}
		}
	}
}
