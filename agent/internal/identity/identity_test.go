package identity

import (
	"os"
	"path/filepath"
	"testing"
)

func tempPath(t *testing.T) string {
	return filepath.Join(os.TempDir(), "jarvis_test_identity")
}

func TestGraphAddAndGet(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	c := g.Add("Always be honest with user", "seed", "core", 1.0)

	if c == nil {
		t.Fatal("expected commitment")
	}
	if c.Statement != "Always be honest with user" {
		t.Errorf("expected statement, got %s", c.Statement)
	}

	got := g.Get(c.ID)
	if got == nil {
		t.Fatal("expected to get commitment by ID")
	}
}

func TestGraphHonorAndBreak(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	c := g.Add("Respond within 5 seconds", "seed", "performance", 0.8)

	g.Honor(c.ID)
	g.Honor(c.ID)
	g.Honor(c.ID)

	got := g.Get(c.ID)
	if got.HonorCount != 3 {
		t.Errorf("expected 3 honors, got %d", got.HonorCount)
	}

	g.Break(c.ID)
	got = g.Get(c.ID)
	if got.BreakCount != 1 {
		t.Errorf("expected 1 break, got %d", got.BreakCount)
	}
}

func TestGraphList(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Commitment A", "seed", "core", 0.5)
	g.Add("Commitment B", "seed", "core", 0.8)

	all := g.List(false)
	if len(all) != 2 {
		t.Errorf("expected 2 commitments, got %d", len(all))
	}

	active := g.List(true)
	if len(active) != 2 {
		t.Errorf("expected 2 active commitments, got %d", len(active))
	}
}

func TestGraphPersistence(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Persist test", "seed", "core", 0.9)
	g.Add("Another test", "seed", "core", 0.7)

	g2 := NewGraph(path)
	if g2.Count() != 2 {
		t.Errorf("expected 2 commitments after reload, got %d", g2.Count())
	}
}

func TestGraphTopCommitments(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	a := g.Add("Low priority", "seed", "core", 0.3)
	b := g.Add("High priority", "seed", "core", 0.9)

	g.Honor(b.ID)
	g.Honor(a.ID)

	top := g.TopCommitments(1)
	if len(top) != 1 {
		t.Fatalf("expected 1 top commitment, got %d", len(top))
	}
	if top[0].Statement != "High priority" {
		t.Errorf("expected High priority, got %s", top[0].Statement)
	}
}

func TestGraphAutoDeactivate(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	c := g.Add("Fragile commitment", "seed", "core", 0.5)

	for i := 0; i < 10; i++ {
		g.Break(c.ID)
	}

	got := g.Get(c.ID)
	if got.Active {
		t.Error("expected commitment to be deactivated after many breaks")
	}
}

func TestNarrativeRegeneration(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Be helpful", "seed", "core", 1.0)
	g.Add("Be concise", "seed", "core", 0.8)

	n := NewNarrator(g)
	narrative := n.Regenerate("TestUser")

	if narrative == "" {
		t.Fatal("expected non-empty narrative")
	}
	if !contains(narrative, "TestUser") {
		t.Error("expected narrative to mention user name")
	}
	if n.narrative.Generation != 1 {
		t.Errorf("expected generation 1, got %d", n.narrative.Generation)
	}
}

func TestNarrativeMultipleGenerations(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	g := NewGraph(path)
	g.Add("Test commitment", "seed", "core", 0.5)

	n := NewNarrator(g)
	n.Regenerate("User")
	n.Regenerate("User")

	if n.narrative.Generation != 2 {
		t.Errorf("expected generation 2, got %d", n.narrative.Generation)
	}
}

func TestRelationshipStages(t *testing.T) {
	r := NewRelationship()

	if r.GetStage() != StageStranger {
		t.Errorf("expected stranger stage, got %s", r.GetStage())
	}

	for i := 0; i < 10; i++ {
		r.RecordInteraction(true)
	}

	stage := r.GetStage()
	if stage == StageStranger {
		t.Error("expected stage to progress past stranger after 10 positive interactions")
	}

	r.RecordInteraction(true)
	r.RecordInteraction(true)
	r.RecordInteraction(true)

	if r.GetTrustLevel() < 0.5 {
		t.Errorf("expected trust > 0.5 after many positive interactions, got %.2f", r.GetTrustLevel())
	}
}

func TestRelationshipNegativeInteraction(t *testing.T) {
	r := NewRelationship()
	trust := r.GetTrustLevel()

	for i := 0; i < 5; i++ {
		r.RecordInteraction(false)
	}

	if r.GetTrustLevel() >= trust {
		t.Error("expected trust to decrease after negative interactions")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
