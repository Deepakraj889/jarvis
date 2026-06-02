package test

import (
	"sync"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
	"github.com/Deepakraj889/jarvis/agent/internal/immune"
)

type RepairAction struct {
	Type        string
	Description string
	Success     bool
}

type AutoRepair struct {
	pool         *evolution.Pool
	corpus       *immune.ResponseCorpus
	surveillance *immune.Surveillance
	therapy      *immune.Therapy
	antibody     *immune.AntibodyEngine
	tickCount    int
	mu           sync.Mutex
}

func NewAutoRepair(pool *evolution.Pool, corpus *immune.ResponseCorpus, surv *immune.Surveillance, therapy *immune.Therapy, antibody *immune.AntibodyEngine) *AutoRepair {
	return &AutoRepair{
		pool:         pool,
		corpus:       corpus,
		surveillance: surv,
		therapy:      therapy,
		antibody:     antibody,
	}
}

func (ar *AutoRepair) Tick() []RepairAction {
	ar.mu.Lock()
	defer ar.mu.Unlock()

	ar.tickCount++
	actions := make([]RepairAction, 0)

	health := ar.surveillance.Check()

	if ar.isDegraded(health) {
		corpusEntries := ar.corpus.Query(10)
		for _, entry := range corpusEntries {
			passed := ar.runCorpusTest(entry)
			if !passed {
				antibody := ar.antibody.Generate("corpus test failed", entry.Prompt)
				ar.therapy.MutationRateAdjustment(evolution.NewGeneIDFromBytes([]byte(antibody.ID)))
				actions = append(actions, RepairAction{
					Type:        "antibody_generated",
					Description: "Generated antibody for: " + entry.Prompt,
					Success:     true,
				})
			}
		}

		population := ar.pool.List("")
		for _, g := range population {
			if g.Fitness < 0.3 {
				action := ar.therapy.CrossoverRepair(g.ID)
				actions = append(actions, RepairAction{
					Type:        action.Type,
					Description: action.Description,
					Success:     action.Success,
				})
			}
		}
	}

	return actions
}

func (ar *AutoRepair) isDegraded(health immune.HealthSnapshot) bool {
	return health.FitnessTrend < -0.05 || health.DegradedGenes > int(float64(health.TotalGenes)*0.2)
}

func (ar *AutoRepair) runCorpusTest(entry immune.CorpusEntry) bool {
	return entry.Tokens > 0 && entry.LatencyMs > 0
}

func (ar *AutoRepair) TickCount() int {
	ar.mu.Lock()
	defer ar.mu.Unlock()
	return ar.tickCount
}
