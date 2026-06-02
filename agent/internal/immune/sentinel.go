package immune

import (
	"sync"
	"time"
)

type SentinelStatus struct {
	Healthy           bool      `json:"healthy"`
	ImmuneActionCount int       `json:"immune_action_count"`
	ImmuneSuccessRate float64   `json:"immune_success_rate"`
	OscillationIndex  float64   `json:"oscillation_index"`
	OracleQueryRate   float64   `json:"oracle_query_rate"`
	LastCheck         time.Time `json:"last_check"`
	InterventionCount int       `json:"intervention_count"`
}

type Sentinel struct {
	mu                 sync.Mutex
	surveillance       *Surveillance
	therapyHistory     []TherapyAction
	actionSuccessCount int
	actionTotalCount   int
	fitnessHistory     []float64
	frozen             bool
	interventionCount  int
}

func NewSentinel(surveillance *Surveillance) *Sentinel {
	return &Sentinel{
		surveillance:   surveillance,
		therapyHistory: make([]TherapyAction, 0, 100),
		fitnessHistory: make([]float64, 0, 50),
	}
}

func (s *Sentinel) Check() SentinelStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	health := s.surveillance.Check()

	s.fitnessHistory = append(s.fitnessHistory, health.AvgFitness)
	if len(s.fitnessHistory) > 50 {
		s.fitnessHistory = s.fitnessHistory[1:]
	}

	oscillationIndex := s.calculateOscillation()

	successRate := 0.0
	if s.actionTotalCount > 0 {
		successRate = float64(s.actionSuccessCount) / float64(s.actionTotalCount)
	}

	status := SentinelStatus{
		Healthy:           !s.frozen && health.AnomalyCount < 3,
		ImmuneActionCount: s.actionTotalCount,
		ImmuneSuccessRate: successRate,
		OscillationIndex:  oscillationIndex,
		OracleQueryRate:   0.05,
		LastCheck:         time.Now(),
		InterventionCount: s.interventionCount,
	}

	if oscillationIndex > 0.5 && s.actionTotalCount > 5 {
		s.frozen = true
		status.Healthy = false
		status.InterventionCount = s.interventionCount + 1
		s.interventionCount++
	}

	return status
}

func (s *Sentinel) RecordAction(action TherapyAction) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.therapyHistory = append(s.therapyHistory, action)
	s.actionTotalCount++

	if action.Success {
		s.actionSuccessCount++
	}
}

func (s *Sentinel) IsFrozen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.frozen
}

func (s *Sentinel) Thaw() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.frozen = false
}

func (s *Sentinel) calculateOscillation() float64 {
	if len(s.fitnessHistory) < 6 {
		return 0
	}

	recent := s.fitnessHistory[len(s.fitnessHistory)-6:]
	directionChanges := 0
	for i := 2; i < len(recent); i++ {
		if (recent[i] > recent[i-1] && recent[i-1] < recent[i-2]) ||
			(recent[i] < recent[i-1] && recent[i-1] > recent[i-2]) {
			directionChanges++
		}
	}

	return float64(directionChanges) / float64(len(recent)-2)
}
