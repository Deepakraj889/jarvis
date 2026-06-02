package personality

import (
	"math"
	"strings"
	"sync"
	"time"
)

type Emotion string

const (
	EmotionJoy         Emotion = "joy"
	EmotionInterest    Emotion = "interest"
	EmotionConfusion   Emotion = "confusion"
	EmotionFrustration Emotion = "frustration"
	EmotionCalm        Emotion = "calm"
	EmotionAnxious     Emotion = "anxious"
)

type EmotionInfo struct {
	Emotion   Emotion
	Intensity float64
}

type EmotionalState struct {
	mu          sync.Mutex
	valence     float64
	arousal     float64
	dominance   float64
	lastUpdated time.Time
}

func NewEmotionalState() *EmotionalState {
	return &EmotionalState{
		valence:     0.2,
		arousal:     0.3,
		dominance:   0.4,
		lastUpdated: time.Now(),
	}
}

func (es *EmotionalState) Update(valence, arousal, dominance float64) {
	es.mu.Lock()
	defer es.mu.Unlock()
	es.valence = math.Max(-1, math.Min(1, valence))
	es.arousal = math.Max(0, math.Min(1, arousal))
	es.dominance = math.Max(0, math.Min(1, dominance))
	es.lastUpdated = time.Now()
}

func (es *EmotionalState) Current() (Emotion, float64) {
	es.mu.Lock()
	defer es.mu.Unlock()

	candidates := []EmotionInfo{
		{EmotionJoy, emotionFit(es.valence, es.arousal, es.dominance, 0.7, 0.6, 0.5)},
		{EmotionInterest, emotionFit(es.valence, es.arousal, es.dominance, 0.3, 0.7, 0.4)},
		{EmotionConfusion, emotionFit(es.valence, es.arousal, es.dominance, -0.3, 0.6, 0.2)},
		{EmotionFrustration, emotionFit(es.valence, es.arousal, es.dominance, -0.6, 0.8, 0.3)},
		{EmotionCalm, emotionFit(es.valence, es.arousal, es.dominance, 0.4, 0.1, 0.5)},
		{EmotionAnxious, emotionFit(es.valence, es.arousal, es.dominance, -0.4, 0.7, 0.2)},
	}

	best := candidates[0]
	for _, c := range candidates[1:] {
		if c.Intensity > best.Intensity {
			best = c
		}
	}

	return best.Emotion, best.Intensity
}

func emotionFit(valence, arousal, dominance, eV, eA, eD float64) float64 {
	vDiff := 1 - math.Abs(valence-eV)
	aDiff := 1 - math.Abs(arousal-eA)
	dDiff := 1 - math.Abs(dominance-eD)
	return (vDiff + aDiff + dDiff) / 3
}

func (es *EmotionalState) RespondTo(userSentiment string) {
	es.mu.Lock()
	defer es.mu.Unlock()

	lower := strings.ToLower(userSentiment)
	switch {
	case strings.Contains(lower, "thank"), strings.Contains(lower, "great"), strings.Contains(lower, "good"), strings.Contains(lower, "love"):
		es.valence = math.Min(1, es.valence+0.2)
		es.arousal = math.Min(1, es.arousal+0.1)
	case strings.Contains(lower, "bad"), strings.Contains(lower, "wrong"), strings.Contains(lower, "fail"):
		es.valence = math.Max(-1, es.valence-0.15)
		es.arousal = math.Min(1, es.arousal+0.15)
		es.dominance = math.Max(0, es.dominance-0.1)
	case strings.Contains(lower, "why"), strings.Contains(lower, "how"), strings.Contains(lower, "?"):
		es.valence = math.Min(1, es.valence+0.05)
		es.arousal = math.Min(1, es.arousal+0.2)
		es.dominance = math.Min(1, es.dominance+0.05)
	case strings.Contains(lower, "stop"), strings.Contains(lower, "no"), strings.Contains(lower, "don"):
		es.valence = math.Max(-1, es.valence-0.2)
		es.arousal = math.Min(1, es.arousal+0.1)
		es.dominance = math.Max(0, es.dominance-0.2)
	}

	es.lastUpdated = time.Now()
}

func (es *EmotionalState) Decay() {
	es.mu.Lock()
	defer es.mu.Unlock()

	elapsed := time.Since(es.lastUpdated).Minutes()
	if elapsed < 1 {
		return
	}

	factor := math.Min(1, elapsed/30)
	es.valence = es.valence * (1 - factor)
	if es.valence < 0.01 && es.valence > -0.01 {
		es.valence = 0
	}
	es.arousal = es.arousal * (1 - factor*0.5)
	es.dominance = es.dominance * (1 - factor*0.3)

	if es.valence < 0.01 && es.valence > -0.01 {
		es.valence = 0
	}
	if es.arousal < 0.01 && es.arousal > -0.01 {
		es.arousal = 0
	}
	if es.dominance < 0.01 && es.dominance > -0.01 {
		es.dominance = 0
	}
}
