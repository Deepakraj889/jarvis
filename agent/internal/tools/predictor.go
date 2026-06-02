package tools

import (
	"sync"
	"time"
)

type OutcomePredictor struct {
	history map[string][]*OutcomeRecord
	mu      sync.RWMutex
}

type OutcomeRecord struct {
	ToolName string
	Input    map[string]interface{}
	Success  bool
	Latency  time.Duration
	Count    int
}

func NewOutcomePredictor() *OutcomePredictor {
	return &OutcomePredictor{
		history: make(map[string][]*OutcomeRecord),
	}
}

func (p *OutcomePredictor) Record(toolName string, input map[string]interface{}, success bool, latency time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.history[toolName] = append(p.history[toolName], &OutcomeRecord{
		ToolName: toolName,
		Input:    input,
		Success:  success,
		Latency:  latency,
		Count:    1,
	})
}

func (p *OutcomePredictor) PredictSuccess(toolName string, input map[string]interface{}) float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	records, ok := p.history[toolName]
	if !ok || len(records) == 0 {
		return 0.5
	}

	var successes int
	for _, r := range records {
		if r.Success {
			successes++
		}
	}

	return float64(successes) / float64(len(records))
}
