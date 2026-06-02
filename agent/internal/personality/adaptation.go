package personality

import (
	"math"
	"sync"
)

type AdaptationTracker struct {
	mu          sync.Mutex
	userAdapted map[string]float64
	agentShift  map[string]float64
}

func NewAdaptationTracker() *AdaptationTracker {
	return &AdaptationTracker{
		userAdapted: make(map[string]float64),
		agentShift:  make(map[string]float64),
	}
}

func (at *AdaptationTracker) RecordUserFeedback(trait string, shift float64) {
	at.mu.Lock()
	defer at.mu.Unlock()

	shift = math.Max(-1, math.Min(1, shift))
	at.userAdapted[trait] += shift
	at.agentShift[trait] += shift * 0.3
}

func (at *AdaptationTracker) AgentShift(trait string) float64 {
	at.mu.Lock()
	defer at.mu.Unlock()
	return math.Round(at.agentShift[trait]*100) / 100
}

func (at *AdaptationTracker) ConsistencyScore() float64 {
	at.mu.Lock()
	defer at.mu.Unlock()

	if len(at.agentShift) == 0 {
		return 1.0
	}

	totalShift := 0.0
	count := 0
	for _, shift := range at.agentShift {
		totalShift += math.Abs(shift)
		count++
	}

	avgShift := totalShift / float64(count)
	score := 1.0 - avgShift
	if score < 0 {
		return 0
	}
	return math.Round(score*100) / 100
}
