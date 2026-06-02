package identity

import (
	"math"
	"sync"
)

type Attractor struct {
	CommitmentID string
	Strength     float64
	Position     []float64
}

type AttractorField struct {
	mu         sync.Mutex
	attractors map[string]*Attractor
	dimensions int
}

func NewAttractorField() *AttractorField {
	return &AttractorField{
		attractors: make(map[string]*Attractor),
		dimensions: 5,
	}
}

func (af *AttractorField) AddAttractor(commitmentID string, strength float64, position []float64) {
	af.mu.Lock()
	defer af.mu.Unlock()

	if len(position) < af.dimensions {
		p := make([]float64, af.dimensions)
		copy(p, position)
		position = p
	}

	af.attractors[commitmentID] = &Attractor{
		CommitmentID: commitmentID,
		Strength:     math.Max(0, math.Min(1, strength)),
		Position:     position[:af.dimensions],
	}
}

func (af *AttractorField) ComputeIntegrity() float64 {
	af.mu.Lock()
	defer af.mu.Unlock()

	if len(af.attractors) == 0 {
		return 1.0
	}

	var sum float64
	for _, attr := range af.attractors {
		sum += attr.Strength
	}

	return math.Min(sum/float64(len(af.attractors)), 1.0)
}

func (af *AttractorField) Drift() float64 {
	af.mu.Lock()
	defer af.mu.Unlock()

	if len(af.attractors) < 2 {
		return 0.0
	}

	var list []*Attractor
	for _, a := range af.attractors {
		list = append(list, a)
	}

	var totalDist float64
	var pairs int
	for i := 0; i < len(list); i++ {
		for j := i + 1; j < len(list); j++ {
			dist := euclideanDistance(list[i].Position, list[j].Position)
			totalDist += dist
			pairs++
		}
	}

	if pairs == 0 {
		return 0.0
	}

	return math.Min(totalDist/float64(pairs), 1.0)
}

func euclideanDistance(a, b []float64) float64 {
	var sum float64
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	for i := 0; i < minLen; i++ {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	return math.Sqrt(sum)
}
