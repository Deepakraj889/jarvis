package identity

import (
	"math"
	"sync"
	"time"
)

type DefiningMoment struct {
	Timestamp   time.Time `json:"timestamp"`
	Event       string    `json:"event"`
	Description string    `json:"description"`
	Impact      float64   `json:"impact"`
}

type IntegrityTracker struct {
	mu              sync.Mutex
	definingMoments []DefiningMoment
}

func NewIntegrityTracker() *IntegrityTracker {
	return &IntegrityTracker{
		definingMoments: make([]DefiningMoment, 0),
	}
}

func (it *IntegrityTracker) RecordDefiningMoment(event, description string, impact float64) {
	it.mu.Lock()
	defer it.mu.Unlock()
	it.definingMoments = append(it.definingMoments, DefiningMoment{
		Timestamp:   time.Now(),
		Event:       event,
		Description: description,
		Impact:      impact,
	})
}

func (it *IntegrityTracker) GetDefiningMoments() []DefiningMoment {
	it.mu.Lock()
	defer it.mu.Unlock()
	result := make([]DefiningMoment, len(it.definingMoments))
	copy(result, it.definingMoments)
	return result
}

func CalculateIntegrity(graph *Graph) float64 {
	commitments := graph.List(true)
	if len(commitments) == 0 {
		return 1.0
	}

	var weightedSum float64
	var totalWeight float64
	for _, c := range commitments {
		weightedSum += c.Consistency * c.Weight
		totalWeight += c.Weight
	}

	if totalWeight == 0 {
		return 0.5
	}
	return math.Min(weightedSum/totalWeight, 1.0)
}

func CheckDrift(current, past NarrativeSnapshot) float64 {
	var score float64

	if current.Purpose != past.Purpose {
		score += 0.4
	}

	currentStrengths := make(map[string]bool)
	for _, s := range current.Strengths {
		currentStrengths[s] = true
	}
	driftCount := 0
	for _, s := range past.Strengths {
		if !currentStrengths[s] {
			driftCount++
		}
	}
	if len(past.Strengths) > 0 {
		score += 0.3 * float64(driftCount) / float64(len(past.Strengths))
	}

	if current.Generation > past.Generation {
		genGap := float64(current.Generation - past.Generation)
		score += 0.2 * math.Min(genGap/10.0, 1.0)
	}

	if current.DefiningMoment != past.DefiningMoment {
		score += 0.1
	}

	return math.Min(score, 1.0)
}
