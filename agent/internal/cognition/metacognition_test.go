package cognition

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Deepakraj889/jarvis/agent/internal/identity"
	"github.com/Deepakraj889/jarvis/agent/internal/memory"
)

func TestMetaCognitionNew(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_meta")
	defer os.RemoveAll(path)

	embed := memory.NewLocalEmbedding(64)
	mem, _ := memory.New(path, embed)
	graph := identity.NewGraph(path)
	narrator := identity.NewNarrator(graph)

	mc := NewMetaCognition(mem, graph, narrator)
	if mc == nil {
		t.Fatal("expected meta cognition")
	}
	mem.Close()
}

func TestMetaCognitionCycle(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_meta2")
	defer os.RemoveAll(path)

	embed := memory.NewLocalEmbedding(64)
	mem, _ := memory.New(path, embed)
	graph := identity.NewGraph(path)
	narrator := identity.NewNarrator(graph)

	mc := NewMetaCognition(mem, graph, narrator)
	insights, err := mc.Cycle(context.Background())
	if err != nil {
		t.Fatalf("Cycle: %v", err)
	}

	if len(insights) == 0 {
		t.Log("no insights generated (may need commitments)")
	}
	mem.Close()
}

func TestMetaCognitionWithCommitments(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_meta3")
	defer os.RemoveAll(path)

	embed := memory.NewLocalEmbedding(64)
	mem, _ := memory.New(path, embed)
	graph := identity.NewGraph(path)
	narrator := identity.NewNarrator(graph)

	graph.Add("Be helpful", "seed", "core", 1.0)
	graph.Add("Be concise", "seed", "core", 0.8)

	mc := NewMetaCognition(mem, graph, narrator)

	for i := 0; i < 3; i++ {
		insights, err := mc.Cycle(context.Background())
		if err != nil {
			t.Fatalf("Cycle %d: %v", i, err)
		}
		t.Logf("Cycle %d: %d insights", i, len(insights))
	}

	if mc.cycleCount != 3 {
		t.Errorf("expected 3 cycles, got %d", mc.cycleCount)
	}
	mem.Close()
}

func TestMetaCognitionSummary(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_meta4")
	defer os.RemoveAll(path)

	embed := memory.NewLocalEmbedding(64)
	mem, _ := memory.New(path, embed)
	graph := identity.NewGraph(path)
	narrator := identity.NewNarrator(graph)

	mc := NewMetaCognition(mem, graph, narrator)
	mc.Cycle(context.Background())

	summary := mc.Summary()
	if summary == "" {
		t.Error("expected non-empty summary")
	}
	t.Log(summary)
	mem.Close()
}

func TestMetaCognitionInsights(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_meta5")
	defer os.RemoveAll(path)

	embed := memory.NewLocalEmbedding(64)
	mem, _ := memory.New(path, embed)
	graph := identity.NewGraph(path)
	narrator := identity.NewNarrator(graph)

	mc := NewMetaCognition(mem, graph, narrator)
	mc.Cycle(context.Background())

	insights := mc.GetInsights()
	if insights == nil {
		t.Error("expected insights slice (may be empty)")
	}
	mem.Close()
}
