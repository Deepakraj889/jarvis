package tools

import (
	"testing"
	"time"
)

func TestNewOutcomePredictor(t *testing.T) {
	p := NewOutcomePredictor()
	if p == nil {
		t.Fatal("expected non-nil predictor")
	}
}

func TestOutcomePredictorRecordAndPredict(t *testing.T) {
	p := NewOutcomePredictor()

	prob := p.PredictSuccess("read_file", nil)
	if prob != 0.5 {
		t.Errorf("expected 0.5 for no history, got %f", prob)
	}

	p.Record("read_file", map[string]interface{}{"path": "a.txt"}, true, 100*time.Millisecond)
	p.Record("read_file", map[string]interface{}{"path": "b.txt"}, true, 200*time.Millisecond)
	p.Record("read_file", map[string]interface{}{"path": "c.txt"}, false, 300*time.Millisecond)

	prob = p.PredictSuccess("read_file", nil)
	if prob != 2.0/3.0 {
		t.Errorf("expected 0.666..., got %f", prob)
	}
}

func TestOutcomePredictorMultipleTools(t *testing.T) {
	p := NewOutcomePredictor()

	p.Record("tool_a", nil, true, 10*time.Millisecond)
	p.Record("tool_a", nil, false, 20*time.Millisecond)
	p.Record("tool_b", nil, true, 5*time.Millisecond)
	p.Record("tool_b", nil, true, 5*time.Millisecond)
	p.Record("tool_b", nil, true, 5*time.Millisecond)

	probA := p.PredictSuccess("tool_a", nil)
	if probA != 0.5 {
		t.Errorf("expected 0.5 for tool_a, got %f", probA)
	}

	probB := p.PredictSuccess("tool_b", nil)
	if probB != 1.0 {
		t.Errorf("expected 1.0 for tool_b, got %f", probB)
	}
}

func TestOutcomePredictorUnknownTool(t *testing.T) {
	p := NewOutcomePredictor()
	prob := p.PredictSuccess("nonexistent", nil)
	if prob != 0.5 {
		t.Errorf("expected 0.5 for unknown tool, got %f", prob)
	}
}
