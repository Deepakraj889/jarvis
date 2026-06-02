package identity

import (
	"os"
	"testing"
)

func TestNewAttractorField(t *testing.T) {
	af := NewAttractorField()
	if af == nil {
		t.Fatal("expected attractor field")
	}
}

func TestAddAttractor(t *testing.T) {
	af := NewAttractorField()
	af.AddAttractor("commit_1", 0.8, []float64{1.0, 1.0, 1.0, 1.0, 1.0})
	af.AddAttractor("commit_2", 0.5, []float64{0.5, 0.5, 0.5, 0.5, 0.5})

	if len(af.attractors) != 2 {
		t.Errorf("expected 2 attractors, got %d", len(af.attractors))
	}
}

func TestComputeIntegrity(t *testing.T) {
	af := NewAttractorField()
	integrity := af.ComputeIntegrity()
	if integrity != 1.0 {
		t.Errorf("expected 1.0 for empty field, got %.2f", integrity)
	}

	af.AddAttractor("commit_1", 1.0, []float64{1.0, 1.0, 1.0, 1.0, 1.0})
	integrity = af.ComputeIntegrity()
	if integrity != 1.0 {
		t.Errorf("expected 1.0 for perfect attractor, got %.2f", integrity)
	}

	af.AddAttractor("commit_2", 0.5, []float64{0.5, 0.5, 0.5, 0.5, 0.5})
	integrity = af.ComputeIntegrity()
	if integrity < 0.5 || integrity > 1.0 {
		t.Errorf("expected integrity between 0.5 and 1.0, got %.2f", integrity)
	}
}

func TestDrift(t *testing.T) {
	af := NewAttractorField()
	drift := af.Drift()
	if drift != 0.0 {
		t.Errorf("expected 0 drift for empty field, got %.2f", drift)
	}

	af.AddAttractor("commit_1", 0.8, []float64{0.0, 0.0, 0.0, 0.0, 0.0})
	drift = af.Drift()
	if drift != 0.0 {
		t.Errorf("expected 0 drift for single attractor, got %.2f", drift)
	}

	af.AddAttractor("commit_2", 0.5, []float64{1.0, 1.0, 1.0, 1.0, 1.0})
	drift = af.Drift()
	if drift <= 0.0 {
		t.Errorf("expected positive drift for divergent attractors, got %.2f", drift)
	}
}

func TestAddAttractorTruncatesPosition(t *testing.T) {
	af := NewAttractorField()
	af.AddAttractor("commit_1", 1.0, []float64{1.0, 2.0, 3.0})

	attr := af.attractors["commit_1"]
	if len(attr.Position) != 5 {
		t.Errorf("expected 5D position, got %dD", len(attr.Position))
	}
}

func TestAddAttractorClampsStrength(t *testing.T) {
	af := NewAttractorField()
	af.AddAttractor("commit_1", 1.5, []float64{1, 1, 1, 1, 1})
	af.AddAttractor("commit_2", -0.5, []float64{1, 1, 1, 1, 1})

	if attr := af.attractors["commit_1"]; attr.Strength != 1.0 {
		t.Errorf("expected clamped 1.0, got %.2f", attr.Strength)
	}
	if attr := af.attractors["commit_2"]; attr.Strength != 0.0 {
		t.Errorf("expected clamped 0.0, got %.2f", attr.Strength)
	}
}

func TestIdentityBuilderNew(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	bt := NewBehaviorTracker()
	builder := NewIdentityBuilder(g, bt)

	if builder == nil {
		t.Fatal("expected identity builder")
	}
}

func TestIdentityBuilderBuild(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Help user efficiently", "seed", "core", 1.0)
	g.Add("Be honest", "seed", "core", 0.9)
	g.Add("Learn continuously", "seed", "core", 0.8)

	bt := NewBehaviorTracker()
	for i := 0; i < 10; i++ {
		bt.Record("check_email", map[string]interface{}{"category": "communication"})
	}

	builder := NewIdentityBuilder(g, bt)
	snapshot := builder.Build()

	if snapshot.Name != "Jarvis" {
		t.Errorf("expected name Jarvis, got %s", snapshot.Name)
	}
	if snapshot.Purpose == "" {
		t.Error("expected non-empty purpose")
	}
}

func TestIdentityBuilderTemporalDepth(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Always improve", "seed", "growth", 0.9)

	bt := NewBehaviorTracker()
	builder := NewIdentityBuilder(g, bt)

	depth := builder.TemporalDepth()

	if depth.Past == "" {
		t.Error("expected non-empty past")
	}
	if depth.Present == "" {
		t.Error("expected non-empty present")
	}
	if depth.Future == "" {
		t.Error("expected non-empty future")
	}
}

func TestIntrospectorNew(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	intro := NewIntrospector(g)

	if intro == nil {
		t.Fatal("expected introspector")
	}
}

func TestIntrospectorSelfIntrospectStranger(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	intro := NewIntrospector(g)

	result := intro.SelfIntrospect(StageStranger)
	if result != "I am Jarvis, an AI assistant." {
		t.Errorf("unexpected stranger intro: %s", result)
	}
}

func TestIntrospectorSelfIntrospectAcquaintance(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Help with tasks", "seed", "core", 1.0)

	intro := NewIntrospector(g)
	result := intro.SelfIntrospect(StageAcquaintance)

	if result == "" {
		t.Error("expected non-empty acquaintance intro")
	}
}

func TestIntrospectorSelfIntrospectFamiliar(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Help with tasks", "seed", "core", 0.9)

	intro := NewIntrospector(g)
	result := intro.SelfIntrospect(StageFamiliar)

	if result == "" {
		t.Error("expected non-empty familiar intro")
	}
}

func TestIntrospectorSelfIntrospectConfidant(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Be trustworthy", "seed", "core", 1.0)
	g.Add("Help efficiently", "seed", "core", 0.8)

	for i := 0; i < 5; i++ {
		g.Honor("Be trustworthy")
		g.Honor("Help efficiently")
	}

	intro := NewIntrospector(g)
	result := intro.SelfIntrospect(StageConfidant)

	if result == "" {
		t.Error("expected non-empty confidant intro")
	}
}

func TestIntrospectorAllStages(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Help users", "seed", "core", 0.7)

	intro := NewIntrospector(g)

	stages := []RelationshipStage{
		StageStranger,
		StageAcquaintance,
		StageFamiliar,
		StageConfidant,
		RelationshipStage("unknown"),
	}

	for _, stage := range stages {
		result := intro.SelfIntrospect(stage)
		if result == "" {
			t.Errorf("expected non-empty result for stage %s", stage)
		}
	}
}
