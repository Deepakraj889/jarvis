package evolution

import (
	"math"
	"sync"
	"time"
)

type TelemetrySignal struct {
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	GeneID    GeneID    `json:"gene_id"`
	Value     float64   `json:"value"`
}

type Telemetry struct {
	mu         sync.Mutex
	signals    []TelemetrySignal
	maxSignals int
}

func NewTelemetry(maxSignals int) *Telemetry {
	return &Telemetry{
		signals:    make([]TelemetrySignal, 0, maxSignals),
		maxSignals: maxSignals,
	}
}

func (t *Telemetry) Record(signal TelemetrySignal) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.signals = append(t.signals, signal)
	if len(t.signals) > t.maxSignals {
		t.signals = t.signals[len(t.signals)-t.maxSignals:]
	}
}

func (t *Telemetry) RecordWindowFocus(geneID GeneID, durationMs int) {
	score := float64(durationMs) / 10000.0
	if score > 1.0 {
		score = 1.0
	}
	if score < -1.0 {
		score = -1.0
	}

	t.Record(TelemetrySignal{
		Timestamp: time.Now(),
		Type:      "window_focus",
		GeneID:    geneID,
		Value:     score,
	})
}

func (t *Telemetry) RecordScroll(geneID GeneID, scrollPercent float64) {
	var score float64
	if scrollPercent > 50 {
		score = 0.3
	} else {
		score = -0.1
	}

	t.Record(TelemetrySignal{
		Timestamp: time.Now(),
		Type:      "scroll",
		GeneID:    geneID,
		Value:     score,
	})
}

func (t *Telemetry) RecordCopyAction(geneID GeneID) {
	t.Record(TelemetrySignal{
		Timestamp: time.Now(),
		Type:      "copy",
		GeneID:    geneID,
		Value:     0.5,
	})
}

func (t *Telemetry) RecordCloseTiming(geneID GeneID, openDurationMs int) {
	var score float64
	if openDurationMs > 5000 {
		score = 0.4
	} else if openDurationMs > 1000 {
		score = 0.1
	} else {
		score = -0.3
	}

	t.Record(TelemetrySignal{
		Timestamp: time.Now(),
		Type:      "close_timing",
		GeneID:    geneID,
		Value:     score,
	})
}

func (t *Telemetry) HeuristicFitness(geneID GeneID) float64 {
	t.mu.Lock()
	defer t.mu.Unlock()

	if len(t.signals) == 0 {
		return 0
	}

	var totalScore float64
	var count int

	for _, sig := range t.signals {
		if sig.GeneID == geneID {
			totalScore += sig.Value
			count++
		}
	}

	if count == 0 {
		return 0
	}

	avg := totalScore / float64(count)
	return math.Max(0, math.Min(1, avg))
}

func (t *Telemetry) RecentSignals(geneID GeneID, n int) []TelemetrySignal {
	t.mu.Lock()
	defer t.mu.Unlock()

	var result []TelemetrySignal
	for i := len(t.signals) - 1; i >= 0 && len(result) < n; i-- {
		if t.signals[i].GeneID == geneID {
			result = append(result, t.signals[i])
		}
	}

	return result
}
