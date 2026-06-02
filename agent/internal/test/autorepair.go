package test

import (
	"fmt"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
	"github.com/Deepakraj889/jarvis/agent/internal/immune"
)

type RepairAction struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Success     bool   `json:"success"`
}

type AutoRepair struct {
	pool         *evolution.Pool
	corpus       *immune.ResponseCorpus
	surveillance *immune.Surveillance
	therapy      *immune.Therapy
	antibody     *immune.AntibodyEngine
	tickCount    int
	immuneMemory *ImmuneMemory
}

func NewAutoRepair(pool *evolution.Pool, corpus *immune.ResponseCorpus, surv *immune.Surveillance, therapy *immune.Therapy, antibody *immune.AntibodyEngine, memory *ImmuneMemory) *AutoRepair {
	return &AutoRepair{
		pool:         pool,
		corpus:       corpus,
		surveillance: surv,
		therapy:      therapy,
		antibody:     antibody,
		immuneMemory: memory,
	}
}

func (ar *AutoRepair) Tick() []RepairAction {
	health := ar.surveillance.Check()
	ar.tickCount++

	var actions []RepairAction

	corpusEntries := ar.corpus.Query(10)
	for _, entry := range corpusEntries {
		if entry.Tokens == 0 {
			actions = append(actions, RepairAction{
				Type:        "corpus_test_failed",
				Description: "corrupt entry: " + entry.Prompt,
				Success:     false,
			})
		}
	}

	if health.AnomalyCount > 0 {
		actions = append(actions, RepairAction{
			Type:        "anomaly_detected",
			Description: fmt.Sprintf("%d anomalies found in gene pool", health.AnomalyCount),
		})
		ar.antibody.Generate("gene_pool_anomaly", fmt.Sprintf("fitness_trend=%.2f anomalies=%d", health.FitnessTrend, health.AnomalyCount))
	}

	if health.FitnessTrend < -0.1 || health.DegradedGenes > health.TotalGenes/3 {
		population := ar.pool.List("")
		for _, g := range population {
			if g.Fitness < 0.2 {
				action := ar.therapy.CrossoverRepair(g.ID)
				actions = append(actions, RepairAction{
					Type:        "therapy",
					Description: action.Description,
					Success:     action.Success,
				})
			}
		}
	}

	for _, a := range actions {
		ar.immuneMemory.Record(a.Type, a.Description, fmt.Sprintf("success=%v", a.Success))
	}

	return actions
}

func (ar *AutoRepair) TickCount() int {
	return ar.tickCount
}
