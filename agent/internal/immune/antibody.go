package immune

import (
	"fmt"
	"sync"
	"time"
)

type Antibody struct {
	ID          string    `json:"id"`
	TargetType  string    `json:"target_type"`
	TestPrompt  string    `json:"test_prompt"`
	Variants    []string  `json:"variants"`
	GeneratedAt time.Time `json:"generated_at"`
	Active      bool      `json:"active"`
	PassCount   int       `json:"pass_count"`
	FailCount   int       `json:"fail_count"`
}

type AntibodyEngine struct {
	mu        sync.RWMutex
	bodies    map[string]*Antibody
	maxBodies int
	counter   int64
}

func NewAntibodyEngine(maxBodies int) *AntibodyEngine {
	return &AntibodyEngine{
		bodies:    make(map[string]*Antibody),
		maxBodies: maxBodies,
	}
}

func (e *AntibodyEngine) Generate(description string, failureContext string) *Antibody {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.counter++
	antibody := &Antibody{
		ID:          fmt.Sprintf("ab-%d-%d", time.Now().UnixNano(), e.counter),
		TargetType:  "gene_fitness",
		TestPrompt:  fmt.Sprintf("Verify: %s", description),
		Variants:    e.generateVariants(description, failureContext),
		GeneratedAt: time.Now(),
		Active:      true,
	}

	e.bodies[antibody.ID] = antibody

	if len(e.bodies) > e.maxBodies {
		oldestID := ""
		var oldestTime time.Time
		for id, ab := range e.bodies {
			if oldestID == "" || ab.GeneratedAt.Before(oldestTime) {
				oldestID = id
				oldestTime = ab.GeneratedAt
			}
		}
		if oldestID != "" {
			delete(e.bodies, oldestID)
		}
	}

	return antibody
}

func (e *AntibodyEngine) generateVariants(description, context string) []string {
	base := fmt.Sprintf("Test: %s | Context: %s", description, context)

	variants := []string{
		base,
		fmt.Sprintf("%s (variant: inverted)", base),
		fmt.Sprintf("%s (variant: boundary)", base),
		fmt.Sprintf("%s (variant: stress)", base),
		fmt.Sprintf("%s (variant: null-input)", base),
		fmt.Sprintf("%s (variant: repeated)", base),
		fmt.Sprintf("%s (variant: concurrent)", base),
		fmt.Sprintf("%s (variant: timeout)", base),
		fmt.Sprintf("%s (variant: concurrent-high-load)", base),
		fmt.Sprintf("%s (variant: edge-concurrent)", base),
	}

	if len(variants) > 10 {
		variants = variants[:10]
	}

	return variants
}

func (e *AntibodyEngine) RecordResult(id string, passed bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	ab, ok := e.bodies[id]
	if !ok {
		return
	}

	if passed {
		ab.PassCount++
	} else {
		ab.FailCount++
	}
}

func (e *AntibodyEngine) Get(id string) *Antibody {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.bodies[id]
}

func (e *AntibodyEngine) List() []*Antibody {
	e.mu.RLock()
	defer e.mu.RUnlock()

	result := make([]*Antibody, 0, len(e.bodies))
	for _, ab := range e.bodies {
		result = append(result, ab)
	}
	return result
}

func (e *AntibodyEngine) Count() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.bodies)
}
