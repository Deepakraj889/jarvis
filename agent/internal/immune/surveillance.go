package immune

import (
	"sync"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
)

type HealthSnapshot struct {
	Timestamp     time.Time `json:"timestamp"`
	TotalGenes    int       `json:"total_genes"`
	AvgFitness    float64   `json:"avg_fitness"`
	Diversity     float64   `json:"diversity"`
	NicheCount    int       `json:"niche_count"`
	FitnessTrend  float64   `json:"fitness_trend"`
	DegradedGenes int       `json:"degraded_genes"`
	AnomalyCount  int       `json:"anomaly_count"`
}

type Surveillance struct {
	mu              sync.RWMutex
	pool            *evolution.Pool
	engine          interface{ AvgFitness() float64 }
	engineDiversity interface{ Diversity() float64 }

	previousAvgFitness float64
	fitnessHistory     []float64
	historyMax         int

	degradedThreshold float64
	anomalyWindow     int
}

func NewSurveillance(pool *evolution.Pool, engine interface{ AvgFitness() float64 }, diversity interface{ Diversity() float64 }) *Surveillance {
	return &Surveillance{
		pool:               pool,
		engine:             engine,
		engineDiversity:    diversity,
		previousAvgFitness: -1,
		fitnessHistory:     make([]float64, 0, 20),
		historyMax:         20,
		degradedThreshold:  0.3,
		anomalyWindow:      5,
	}
}

func (s *Surveillance) Check() HealthSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	population := s.pool.List("")
	totalGenes := len(population)

	avgFitness := 0.0
	if s.engine != nil {
		avgFitness = s.engine.AvgFitness()
	}

	diversity := 0.0
	if s.engineDiversity != nil {
		diversity = s.engineDiversity.Diversity()
	}

	niches := make(map[string]int)
	degradedCount := 0
	for _, g := range population {
		niches[g.Kind]++
		if g.Fitness < s.degradedThreshold {
			degradedCount++
		}
	}

	nicheCount := len(niches)

	fitnessTrend := 0.0
	if s.previousAvgFitness > 0 {
		fitnessTrend = avgFitness - s.previousAvgFitness
	}
	s.previousAvgFitness = avgFitness

	s.fitnessHistory = append(s.fitnessHistory, avgFitness)
	if len(s.fitnessHistory) > s.historyMax {
		s.fitnessHistory = s.fitnessHistory[1:]
	}

	anomalyCount := s.detectAnomalies()

	return HealthSnapshot{
		Timestamp:     time.Now(),
		TotalGenes:    totalGenes,
		AvgFitness:    avgFitness,
		Diversity:     diversity,
		NicheCount:    nicheCount,
		FitnessTrend:  fitnessTrend,
		DegradedGenes: degradedCount,
		AnomalyCount:  anomalyCount,
	}
}

func (s *Surveillance) detectAnomalies() int {
	if len(s.fitnessHistory) < s.anomalyWindow {
		return 0
	}

	window := s.fitnessHistory[len(s.fitnessHistory)-s.anomalyWindow:]
	if len(window) < 2 {
		return 0
	}

	anomalies := 0
	for i := 1; i < len(window); i++ {
		drop := window[i-1] - window[i]
		if drop > 0.2 {
			anomalies++
		}
	}

	oscillationCount := 0
	for i := 2; i < len(window); i++ {
		if (window[i] > window[i-1] && window[i-1] < window[i-2]) ||
			(window[i] < window[i-1] && window[i-1] > window[i-2]) {
			oscillationCount++
		}
	}
	if oscillationCount >= 3 {
		anomalies += oscillationCount / 2
	}

	return anomalies
}

func (s *Surveillance) IsDegraded() bool {
	health := s.Check()
	return health.FitnessTrend < -0.1 && health.DegradedGenes > int(float64(health.TotalGenes)*0.3)
}

func (s *Surveillance) GetFitnessHistory() []float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	history := make([]float64, len(s.fitnessHistory))
	copy(history, s.fitnessHistory)
	return history
}
