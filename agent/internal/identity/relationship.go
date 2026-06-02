package identity

import (
	"sync"
	"time"
)

type RelationshipStage string

const (
	StageStranger     RelationshipStage = "stranger"
	StageAcquaintance RelationshipStage = "acquaintance"
	StageFamiliar     RelationshipStage = "familiar"
	StageConfidant    RelationshipStage = "confidant"
)

type RelationshipModel struct {
	mu               sync.RWMutex
	Stage            RelationshipStage `json:"stage"`
	TrustLevel       float64           `json:"trust_level"`
	Rapport          float64           `json:"rapport"`
	AutonomyLevel    float64           `json:"autonomy_level"`
	StageSince       time.Time         `json:"stage_since"`
	InteractionCount int               `json:"interaction_count"`
	LastInteraction  time.Time         `json:"last_interaction"`
}

func NewRelationship() *RelationshipModel {
	return &RelationshipModel{
		Stage:         StageStranger,
		TrustLevel:    0.2,
		Rapport:       0.1,
		AutonomyLevel: 0.1,
		StageSince:    time.Now(),
	}
}

func (r *RelationshipModel) RecordInteraction(positive bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.InteractionCount++
	r.LastInteraction = time.Now()

	if positive {
		r.TrustLevel += 0.05
		r.Rapport += 0.03
	} else {
		r.TrustLevel -= 0.03
		r.Rapport -= 0.02
	}

	r.TrustLevel = clamp(r.TrustLevel, 0, 1)
	r.Rapport = clamp(r.Rapport, 0, 1)

	r.updateStage()
	r.updateAutonomy()
}

func (r *RelationshipModel) GetStage() RelationshipStage {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.Stage
}

func (r *RelationshipModel) GetTrustLevel() float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.TrustLevel
}

func (r *RelationshipModel) GetAutonomyLevel() float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.AutonomyLevel
}

func (r *RelationshipModel) updateStage() {
	avg := (r.TrustLevel + r.Rapport) / 2.0

	var newStage RelationshipStage
	switch {
	case avg >= 0.7:
		newStage = StageConfidant
	case avg >= 0.45:
		newStage = StageFamiliar
	case avg >= 0.2:
		newStage = StageAcquaintance
	default:
		newStage = StageStranger
	}

	if newStage != r.Stage {
		r.Stage = newStage
		r.StageSince = time.Now()
	}
}

func (r *RelationshipModel) updateAutonomy() {
	r.AutonomyLevel = r.TrustLevel*0.6 + r.Rapport*0.4
}

func clamp(val, min, max float64) float64 {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}
