package immune

import (
	"sync"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
)

type InflammationLevel int

const (
	InflammationNone   InflammationLevel = 0
	InflammationMild   InflammationLevel = 1
	InflammationAcute  InflammationLevel = 2
	InflammationSevere InflammationLevel = 3
)

func (l InflammationLevel) String() string {
	switch l {
	case InflammationNone:
		return "none"
	case InflammationMild:
		return "mild"
	case InflammationAcute:
		return "acute"
	case InflammationSevere:
		return "severe"
	default:
		return "unknown"
	}
}

type InflammationResponse struct {
	mu             sync.Mutex
	pool           *evolution.Pool
	level          InflammationLevel
	frozenNiches   map[string]bool
	tickCount      int
	resolutionTick int
	lastTriggered  time.Time
}

func NewInflammationResponse(pool *evolution.Pool) *InflammationResponse {
	return &InflammationResponse{
		pool:         pool,
		level:        InflammationNone,
		frozenNiches: make(map[string]bool),
		tickCount:    0,
	}
}

type InflammatoryEvent struct {
	Level        InflammationLevel `json:"level"`
	Trigger      string            `json:"trigger"`
	FrozenNiches []string          `json:"frozen_niches"`
	Timestamp    time.Time         `json:"timestamp"`
	Resolved     bool              `json:"resolved"`
}

func (ir *InflammationResponse) Evaluate(health HealthSnapshot) *InflammatoryEvent {
	ir.mu.Lock()
	defer ir.mu.Unlock()

	ir.tickCount++

	if health.FitnessTrend < -0.2 && health.DegradedGenes > int(float64(health.TotalGenes)*0.3) {
		ir.level = InflammationSevere
	} else if health.FitnessTrend < -0.15 {
		ir.level = InflammationAcute
	} else if health.FitnessTrend < -0.1 {
		ir.level = InflammationMild
	} else if ir.level > InflammationNone && ir.tickCount >= ir.resolutionTick+3 {
		ir.level = InflammationNone
		ir.frozenNiches = make(map[string]bool)
		return &InflammatoryEvent{
			Level:        InflammationNone,
			Trigger:      "resolved",
			FrozenNiches: nil,
			Timestamp:    time.Now(),
			Resolved:     true,
		}
	}

	if ir.level >= InflammationMild {
		ir.lastTriggered = time.Now()
		ir.resolutionTick = ir.tickCount

		population := ir.pool.List("")
		bottomNiches := make(map[string]int)
		for _, g := range population {
			if g.Fitness < 0.3 {
				bottomNiches[g.Kind]++
			}
		}

		var frozenList []string
		for niche := range bottomNiches {
			ir.frozenNiches[niche] = true
			frozenList = append(frozenList, niche)
		}

		return &InflammatoryEvent{
			Level:        ir.level,
			Trigger:      "fitness_drop",
			FrozenNiches: frozenList,
			Timestamp:    time.Now(),
			Resolved:     false,
		}
	}

	return nil
}

func (ir *InflammationResponse) IsFrozen(niche string) bool {
	ir.mu.Lock()
	defer ir.mu.Unlock()
	return ir.frozenNiches[niche]
}

func (ir *InflammationResponse) Thaw(niche string) {
	ir.mu.Lock()
	defer ir.mu.Unlock()
	delete(ir.frozenNiches, niche)
}

func (ir *InflammationResponse) Level() InflammationLevel {
	ir.mu.Lock()
	defer ir.mu.Unlock()
	return ir.level
}
