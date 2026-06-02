package communication

import (
	"container/heap"
	"sync"
	"time"
)

type DeliveryStrategy string

const (
	Immediate    DeliveryStrategy = "immediate"
	NextBreak    DeliveryStrategy = "next_break"
	WhenIdle     DeliveryStrategy = "when_idle"
	DailySummary DeliveryStrategy = "daily_summary"
)

type Message struct {
	ID         string            `json:"id"`
	Priority   int               `json:"priority"`
	Text       string            `json:"text"`
	VisualCard string            `json:"visual_card,omitempty"`
	FullText   string            `json:"full_text,omitempty"`
	Strategy   DeliveryStrategy  `json:"strategy"`
	CreatedAt  time.Time         `json:"created_at"`
	Delivered  bool              `json:"delivered"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

type priorityQueue []*Message

func (pq priorityQueue) Len() int            { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool  { return pq[i].Priority > pq[j].Priority }
func (pq priorityQueue) Swap(i, j int)       { pq[i], pq[j] = pq[j], pq[i] }
func (pq *priorityQueue) Push(x interface{}) { *pq = append(*pq, x.(*Message)) }
func (pq *priorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*pq = old[:n-1]
	return item
}

type Queue struct {
	mu       sync.Mutex
	pq       priorityQueue
	pqNotify chan struct{}
	closed   chan struct{}
	wg       sync.WaitGroup
	listener func(Message)
}

func NewQueue() *Queue {
	q := &Queue{
		pq:       make(priorityQueue, 0),
		pqNotify: make(chan struct{}, 1),
		closed:   make(chan struct{}),
	}
	heap.Init(&q.pq)
	return q
}

func (q *Queue) Start(listener func(Message)) {
	q.listener = listener
	q.wg.Add(1)
	go q.processor()
}

func (q *Queue) Stop() {
	close(q.closed)
	q.wg.Wait()
}

func (q *Queue) Enqueue(msg Message) {
	q.mu.Lock()
	heap.Push(&q.pq, &msg)
	q.mu.Unlock()

	select {
	case q.pqNotify <- struct{}{}:
	default:
	}
}

func (q *Queue) EnqueueImmediate(text string, priority int) {
	q.Enqueue(Message{
		ID:        msgID(),
		Text:      text,
		Priority:  priority,
		Strategy:  Immediate,
		CreatedAt: time.Now(),
	})
}

func (q *Queue) EnqueueVisualCard(text, card string, priority int) {
	q.Enqueue(Message{
		ID:         msgID(),
		Text:       text,
		VisualCard: card,
		Priority:   priority,
		Strategy:   Immediate,
		CreatedAt:  time.Now(),
	})
}

func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.pq.Len()
}

func (q *Queue) processor() {
	defer q.wg.Done()

	for {
		select {
		case <-q.pqNotify:
			q.deliverReady()
		case <-q.closed:
			return
		}
	}
}

func (q *Queue) deliverReady() {
	for {
		q.mu.Lock()
		if q.pq.Len() == 0 {
			q.mu.Unlock()
			return
		}
		msg := heap.Pop(&q.pq).(*Message)
		q.mu.Unlock()

		if msg.Strategy != Immediate {
			time.Sleep(100 * time.Millisecond)
		}

		if q.listener != nil {
			msg.Delivered = true
			q.listener(*msg)
		}
	}
}

var msgCounter int64

func msgID() string {
	msgCounter++
	return "msg"
}

func (q *Queue) Clear() {
	q.mu.Lock()
	q.pq = make(priorityQueue, 0)
	heap.Init(&q.pq)
	q.mu.Unlock()
}
