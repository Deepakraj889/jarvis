package test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
	"github.com/Deepakraj889/jarvis/agent/internal/immune"
)

func TestNewAutoRepair(t *testing.T) {
	pool := evolution.NewPool(100)
	corpus := immune.NewResponseCorpus(filepath.Join(os.TempDir(), "jarvis_test_ar"), 100)
	defer os.RemoveAll(filepath.Join(os.TempDir(), "jarvis_test_ar"))

	surv := immune.NewSurveillance(pool, nil, nil)
	therapy := immune.NewTherapy(pool)
	antibody := immune.NewAntibodyEngine(50)

	mem := NewImmuneMemory(filepath.Join(os.TempDir(), "jarvis_test_ar_mem"))
	ar := NewAutoRepair(pool, corpus, surv, therapy, antibody, mem)
	if ar == nil {
		t.Fatal("expected AutoRepair")
	}
}

func TestAutoRepairTick(t *testing.T) {
	pool := evolution.NewPool(100)
	corpusPath := filepath.Join(os.TempDir(), "jarvis_test_ar_tick")
	defer os.RemoveAll(corpusPath)

	corpus := immune.NewResponseCorpus(corpusPath, 100)
	corpus.Record(immune.CorpusEntry{
		Prompt:    "test prompt",
		Response:  "test response",
		Tokens:    50,
		LatencyMs: 100,
	})

	surv := immune.NewSurveillance(pool, nil, nil)
	therapy := immune.NewTherapy(pool)
	antibody := immune.NewAntibodyEngine(50)
	mem := NewImmuneMemory(filepath.Join(os.TempDir(), "jarvis_test_ar_tick_mem"))

	ar := NewAutoRepair(pool, corpus, surv, therapy, antibody, mem)
	actions := ar.Tick()
	if actions == nil || len(actions) != 0 {
		t.Logf("Tick returned %d actions", len(actions))
	}
}

func TestAutoRepairTickDegraded(t *testing.T) {
	pool := evolution.NewPool(100)
	corpusPath := filepath.Join(os.TempDir(), "jarvis_test_ar_degraded")
	defer os.RemoveAll(corpusPath)

	corpus := immune.NewResponseCorpus(corpusPath, 100)
	corpus.Record(immune.CorpusEntry{
		Prompt: "broken test",
		Tokens: 0,
	})

	surv := immune.NewSurveillance(pool, nil, nil)
	therapy := immune.NewTherapy(pool)
	antibody := immune.NewAntibodyEngine(50)
	mem := NewImmuneMemory(filepath.Join(os.TempDir(), "jarvis_test_ar_degraded_mem"))

	ar := NewAutoRepair(pool, corpus, surv, therapy, antibody, mem)
	actions := ar.Tick()

	t.Logf("Tick actions: %d", len(actions))
}

func TestAutoRepairTickCount(t *testing.T) {
	pool := evolution.NewPool(100)
	corpus := immune.NewResponseCorpus(filepath.Join(os.TempDir(), "jarvis_test_ar_count"), 100)
	defer os.RemoveAll(filepath.Join(os.TempDir(), "jarvis_test_ar_count"))

	surv := immune.NewSurveillance(pool, nil, nil)
	therapy := immune.NewTherapy(pool)
	antibody := immune.NewAntibodyEngine(50)
	mem := NewImmuneMemory(filepath.Join(os.TempDir(), "jarvis_test_ar_count_mem"))

	ar := NewAutoRepair(pool, corpus, surv, therapy, antibody, mem)
	ar.Tick()
	ar.Tick()

	if ar.TickCount() != 2 {
		t.Errorf("expected 2 ticks, got %d", ar.TickCount())
	}
}
