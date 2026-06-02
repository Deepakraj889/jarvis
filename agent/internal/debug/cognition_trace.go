package debug

import (
	"sync"
	"time"
)

type CognitionTracer struct {
	mu      sync.Mutex
	traces  map[uint64][]CognitionStep
	maxSize int
}

type CognitionStep struct {
	Timestamp    time.Time
	NodeID       uint64
	Purpose      string
	InputTokens  int
	OutputTokens int
	Latency      time.Duration
	Confidence   float64
}

func NewCognitionTracer(maxSize int) *CognitionTracer {
	return &CognitionTracer{
		traces:  make(map[uint64][]CognitionStep),
		maxSize: maxSize,
	}
}

func (ct *CognitionTracer) Record(step CognitionStep) {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	if step.Timestamp.IsZero() {
		step.Timestamp = time.Now()
	}

	ct.traces[step.NodeID] = append(ct.traces[step.NodeID], step)

	if len(ct.traces[step.NodeID]) > ct.maxSize {
		ct.traces[step.NodeID] = ct.traces[step.NodeID][len(ct.traces[step.NodeID])-ct.maxSize:]
	}
}

func (ct *CognitionTracer) GetTrace(id uint64) []CognitionStep {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	trace, ok := ct.traces[id]
	if !ok {
		return nil
	}

	result := make([]CognitionStep, len(trace))
	copy(result, trace)
	return result
}

func (ct *CognitionTracer) RecentTraces(n int) map[uint64][]CognitionStep {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	if n <= 0 || n > len(ct.traces) {
		n = len(ct.traces)
	}

	ids := make([]uint64, 0, len(ct.traces))
	for id := range ct.traces {
		ids = append(ids, id)
	}

	start := len(ids) - n
	if start < 0 {
		start = 0
	}

	result := make(map[uint64][]CognitionStep)
	for _, id := range ids[start:] {
		trace := ct.traces[id]
		cp := make([]CognitionStep, len(trace))
		copy(cp, trace)
		result[id] = cp
	}
	return result
}

func (ct *CognitionTracer) TraceCount() int {
	ct.mu.Lock()
	defer ct.mu.Unlock()
	return len(ct.traces)
}

func (ct *CognitionTracer) StepCount(id uint64) int {
	ct.mu.Lock()
	defer ct.mu.Unlock()
	return len(ct.traces[id])
}
