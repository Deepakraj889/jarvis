package cognition

import (
	"container/heap"
	"context"
	"sync"
	"time"
)

type ReasoningDebt struct {
	ID            string          `json:"id"`
	Question      string          `json:"question"`
	QuickAnswer   string          `json:"quick_answer"`
	RequiredDepth int             `json:"required_depth"`
	ScheduledFor  time.Time       `json:"scheduled_for"`
	Priority      float64         `json:"priority"`
	Result        *ThinkingResult `json:"result,omitempty"`
	Context       string          `json:"context"`
	Status        string          `json:"status"`
}

type debtHeap []*ReasoningDebt

func (h debtHeap) Len() int            { return len(h) }
func (h debtHeap) Less(i, j int) bool  { return h[i].Priority > h[j].Priority }
func (h debtHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *debtHeap) Push(x interface{}) { *h = append(*h, x.(*ReasoningDebt)) }
func (h *debtHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*h = old[:n-1]
	return item
}

type DebtScheduler struct {
	mu      sync.Mutex
	heap    debtHeap
	thinker ThinkerInterface
	ticker  *time.Ticker
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func NewDebtScheduler(thinker ThinkerInterface) *DebtScheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &DebtScheduler{
		heap:    make(debtHeap, 0),
		thinker: thinker,
		ticker:  time.NewTicker(30 * time.Second),
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (ds *DebtScheduler) Start() {
	heap.Init(&ds.heap)
	ds.wg.Add(1)
	go ds.run()
}

func (ds *DebtScheduler) Stop() {
	ds.cancel()
	ds.wg.Wait()
}

func (ds *DebtScheduler) Queue(debt ReasoningDebt) {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if debt.ID == "" {
		debt.ID = "debt"
	}
	if debt.ScheduledFor.IsZero() {
		debt.ScheduledFor = time.Now()
	}
	debt.Status = "queued"

	heap.Push(&ds.heap, &debt)
}

func (ds *DebtScheduler) QueueQuick(question, answer string, depth int, priority float64) {
	ds.Queue(ReasoningDebt{
		Question:      question,
		QuickAnswer:   answer,
		RequiredDepth: depth,
		Priority:      priority,
	})
}

func (ds *DebtScheduler) Len() int {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.heap.Len()
}

func (ds *DebtScheduler) PendingCount() int {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	return ds.heap.Len()
}

func (ds *DebtScheduler) run() {
	defer ds.wg.Done()

	for {
		select {
		case <-ds.ticker.C:
			ds.processDue()
		case <-ds.ctx.Done():
			return
		}
	}
}

func (ds *DebtScheduler) processDue() {
	ds.mu.Lock()
	if ds.heap.Len() == 0 {
		ds.mu.Unlock()
		return
	}

	debt := heap.Pop(&ds.heap).(*ReasoningDebt)
	ds.mu.Unlock()

	if time.Now().Before(debt.ScheduledFor) {
		ds.Queue(*debt)
		return
	}

	debt.Status = "processing"

	req := ThinkingRequest{
		Purpose: "deep-think",
		Context: debt.Question,
		Budget:  debt.RequiredDepth * 256,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := ds.thinker.Think(ctx, req)
	if err != nil {
		debt.Status = "failed"
		return
	}

	debt.Result = result
	debt.Status = "completed"
}

func (ds *DebtScheduler) SetTickInterval(d time.Duration) {
	ds.ticker.Reset(d)
}
