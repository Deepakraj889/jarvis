package identity

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBehaviorTrackerNew(t *testing.T) {
	bt := NewBehaviorTracker()
	if bt == nil {
		t.Fatal("expected behavior tracker")
	}
}

func TestBehaviorTrackerRecord(t *testing.T) {
	bt := NewBehaviorTracker()
	bt.Record("check_email", nil)
	bt.Record("check_email", nil)
	bt.Record("check_email", nil)

	stats := make(map[string]int)
	bt.Record("check_email", nil)
	stats["check_email"] = 4

	t.Logf("Recorded check_email multiple times")
}

func TestBehaviorTrackerGenerateCommitments(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_behavior")
	defer os.RemoveAll(path)

	g := NewGraph(path)
	bt := NewBehaviorTracker()

	for i := 0; i < 8; i++ {
		bt.Record("frequent_action", map[string]interface{}{"detail": "test"})
	}

	bt.GenerateCommitments(g)

	if g.ActiveCount() > 0 {
		t.Logf("Commitments generated: %d active", g.ActiveCount())
	} else {
		t.Log("No commitments generated yet")
	}
}

func TestCalculateIntegrity(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_integrity")
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Keep promises", "seed", "core", 1.0)
	g.Add("Be on time", "seed", "core", 0.8)

	integrity := CalculateIntegrity(g)
	if integrity < 0 || integrity > 1 {
		t.Errorf("expected integrity between 0 and 1, got %.2f", integrity)
	}
	t.Logf("Integrity: %.2f", integrity)
}

func TestCalculateIntegrityEmpty(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_integrity2")
	defer os.RemoveAll(path)

	g := NewGraph(path)
	integrity := CalculateIntegrity(g)
	if integrity <= 0 || integrity > 1 {
		t.Errorf("expected 0-1 for no commitments, got %.2f", integrity)
	}
	t.Logf("Integrity with no commitments: %.2f", integrity)
}

func TestCheckDrift(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_drift")
	defer os.RemoveAll(path)

	g := NewGraph(path)
	n := NewNarrator(g)

	past := n.GetNarrative()
	n.Regenerate("User")
	present := n.GetNarrative()

	drift := CheckDrift(past, present)
	if drift < 0 {
		t.Errorf("expected non-negative drift, got %.2f", drift)
	}
	t.Logf("Drift: %.2f", drift)
}

func TestCheckDriftIdentical(t *testing.T) {
	past := NarrativeSnapshot{}
	present := NarrativeSnapshot{}
	drift := CheckDrift(past, present)
	if drift != 0 {
		t.Errorf("expected 0 for identical, got %.2f", drift)
	}
}

func TestNewIntegrityTracker(t *testing.T) {
	it := NewIntegrityTracker()
	if it == nil {
		t.Fatal("expected integrity tracker")
	}
}

func TestIntegrityTrackerDefiningMoments(t *testing.T) {
	it := NewIntegrityTracker()
	it.RecordDefiningMoment("first_greeting", "Agent greeted user for the first time", 1.0)

	moments := it.GetDefiningMoments()
	if len(moments) != 1 {
		t.Errorf("expected 1 moment, got %d", len(moments))
	}
	if moments[0].Description != "Agent greeted user for the first time" {
		t.Errorf("unexpected description: %s", moments[0].Description)
	}
}

func TestBehaviorTrackerThreshold(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_bt")
	defer os.RemoveAll(path)

	bt := NewBehaviorTracker()
	bt.Record("rare_action", nil)
	bt.Record("rare_action", nil)

	g := NewGraph(path)
	bt.GenerateCommitments(g)

	before := g.ActiveCount()
	for i := 0; i < 10; i++ {
		bt.Record("rare_action", nil)
	}
	bt.GenerateCommitments(g)

	after := g.ActiveCount()
	if after > before {
		t.Logf("Commitments increased: %d -> %d", before, after)
	}
}
