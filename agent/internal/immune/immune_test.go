package immune

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
)

func newTestPool(t *testing.T) *evolution.Pool {
	return evolution.NewPool(100)
}

func TestSurveillanceCheck(t *testing.T) {
	pool := newTestPool(t)
	s := NewSurveillance(pool, nil, nil)

	health := s.Check()
	if health.TotalGenes == 0 {
		t.Fatal("expected genes in pool")
	}
	if health.Timestamp.IsZero() {
		t.Error("expected non-zero timestamp")
	}
	t.Logf("Health: %+v", health)
}

func TestSurveillanceDegraded(t *testing.T) {
	pool := newTestPool(t)
	s := NewSurveillance(pool, nil, nil)

	degraded := s.IsDegraded()
	t.Logf("Is degraded: %v", degraded)
}

func TestSurveillanceFitnessHistory(t *testing.T) {
	pool := newTestPool(t)
	s := NewSurveillance(pool, nil, nil)

	for i := 0; i < 10; i++ {
		s.Check()
	}

	history := s.GetFitnessHistory()
	if len(history) == 0 {
		t.Error("expected fitness history")
	}
	t.Logf("Fitness history length: %d", len(history))
}

func TestTherapyAncestorReversion(t *testing.T) {
	pool := newTestPool(t)
	therapy := NewTherapy(pool)

	genes := pool.List("")
	if len(genes) == 0 {
		t.Fatal("expected genes")
	}

	action := therapy.AncestorReversion(genes[0].ID)
	t.Logf("Ancestor reversion: %s (success=%v)", action.Description, action.Success)
}

func TestTherapyCrossoverRepair(t *testing.T) {
	pool := newTestPool(t)
	therapy := NewTherapy(pool)

	genes := pool.List("")
	if len(genes) == 0 {
		t.Fatal("expected genes")
	}

	action := therapy.CrossoverRepair(genes[0].ID)
	t.Logf("Crossover repair: %s (success=%v)", action.Description, action.Success)
}

func TestTherapyNicheRestoration(t *testing.T) {
	pool := newTestPool(t)
	therapy := NewTherapy(pool)

	oracleGenes := evolution.SeedGenes()
	action := therapy.NicheRestoration("curiosity", oracleGenes)
	t.Logf("Niche restoration: %s (success=%v)", action.Description, action.Success)
}

func TestAntibodyGenerate(t *testing.T) {
	engine := NewAntibodyEngine(100)
	ab := engine.Generate("test failure", "context info")

	if ab == nil {
		t.Fatal("expected antibody")
	}
	if ab.TestPrompt == "" {
		t.Error("expected test prompt")
	}
	if len(ab.Variants) < 3 {
		t.Errorf("expected at least 3 variants, got %d", len(ab.Variants))
	}
}

func TestAntibodyListAndCount(t *testing.T) {
	engine := NewAntibodyEngine(100)

	engine.Generate("fail 1", "ctx")
	engine.Generate("fail 2", "ctx")

	if engine.Count() != 2 {
		t.Errorf("expected 2 antibodies, got %d", engine.Count())
	}

	list := engine.List()
	if len(list) != 2 {
		t.Errorf("expected 2 in list, got %d", len(list))
	}
}

func TestAntibodyRecordResult(t *testing.T) {
	engine := NewAntibodyEngine(100)
	ab := engine.Generate("test", "ctx")

	engine.RecordResult(ab.ID, true)
	engine.RecordResult(ab.ID, true)
	engine.RecordResult(ab.ID, false)

	got := engine.Get(ab.ID)
	if got.PassCount != 2 {
		t.Errorf("expected 2 passes, got %d", got.PassCount)
	}
	if got.FailCount != 1 {
		t.Errorf("expected 1 fail, got %d", got.FailCount)
	}
}

func TestAntibodyMaxBodies(t *testing.T) {
	engine := NewAntibodyEngine(3)

	for i := 0; i < 10; i++ {
		engine.Generate("test", "ctx")
	}

	if engine.Count() > 3 {
		t.Errorf("expected at most 3 antibodies, got %d", engine.Count())
	}
}

func TestInflammationEvaluate(t *testing.T) {
	pool := newTestPool(t)
	ir := NewInflammationResponse(pool)

	health := HealthSnapshot{
		FitnessTrend:  -0.05,
		DegradedGenes: 0,
		TotalGenes:    10,
	}

	event := ir.Evaluate(health)
	if event != nil {
		t.Logf("Inflammatory event: level=%s, trigger=%s", event.Level, event.Trigger)
	}
}

func TestInflammationFreezeThaw(t *testing.T) {
	pool := newTestPool(t)
	ir := NewInflammationResponse(pool)

	health := HealthSnapshot{
		FitnessTrend:  -0.25,
		DegradedGenes: 5,
		TotalGenes:    10,
	}

	event := ir.Evaluate(health)
	if event == nil {
		t.Fatal("expected inflammatory event")
	}

	if !ir.IsFrozen("concern") {
		t.Log("no frozen niches (concern may not be degraded)")
	}

	ir.Thaw("concern")
}

func TestInflammationResolution(t *testing.T) {
	pool := newTestPool(t)
	ir := NewInflammationResponse(pool)

	badHealth := HealthSnapshot{FitnessTrend: -0.3, DegradedGenes: 8, TotalGenes: 10}
	ir.Evaluate(badHealth)

	for i := 0; i < 5; i++ {
		goodHealth := HealthSnapshot{FitnessTrend: 0.05, DegradedGenes: 1, TotalGenes: 10}
		ir.Evaluate(goodHealth)
	}

	if ir.Level() != InflammationNone {
		t.Logf("Inflammation level: %s", ir.Level())
	}
}

func TestSentinelCheck(t *testing.T) {
	pool := newTestPool(t)
	surv := NewSurveillance(pool, nil, nil)
	sentinel := NewSentinel(surv)

	status := sentinel.Check()
	if status.LastCheck.IsZero() {
		t.Error("expected non-zero last check time")
	}
	t.Logf("Sentinel status: healthy=%v, actions=%d, oscillation=%.2f",
		status.Healthy, status.ImmuneActionCount, status.OscillationIndex)
}

func TestSentinelRecordAction(t *testing.T) {
	pool := newTestPool(t)
	surv := NewSurveillance(pool, nil, nil)
	sentinel := NewSentinel(surv)

	sentinel.RecordAction(TherapyAction{Type: "test", Success: true})
	sentinel.RecordAction(TherapyAction{Type: "test", Success: false})
	sentinel.RecordAction(TherapyAction{Type: "test", Success: true})

	status := sentinel.Check()
	if status.ImmuneActionCount != 3 {
		t.Errorf("expected 3 actions, got %d", status.ImmuneActionCount)
	}
}

func TestSentinelFreezeThaw(t *testing.T) {
	pool := newTestPool(t)
	surv := NewSurveillance(pool, nil, nil)
	sentinel := NewSentinel(surv)

	if sentinel.IsFrozen() {
		t.Fatal("should not be frozen initially")
	}

	sentinel.Thaw()
}

func TestResponseCorpusRecord(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_corpus")
	defer os.RemoveAll(path)

	corpus := NewResponseCorpus(path, 100)
	corpus.Record(CorpusEntry{
		Prompt:   "hello",
		Response: "hi",
		Model:    "gpt-4",
		Tokens:   10,
	})

	if corpus.Count() != 1 {
		t.Errorf("expected 1 entry, got %d", corpus.Count())
	}
}

func TestResponseCorpusQuery(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_corpus2")
	defer os.RemoveAll(path)

	corpus := NewResponseCorpus(path, 100)
	for i := 0; i < 10; i++ {
		corpus.Record(CorpusEntry{Prompt: "test", Response: "resp", Model: "gpt-4"})
	}

	entries := corpus.Query(5)
	if len(entries) != 5 {
		t.Errorf("expected 5 entries, got %d", len(entries))
	}
}

func TestResponseCorpusPersistence(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_corpus3")
	defer os.RemoveAll(path)

	c1 := NewResponseCorpus(path, 100)
	c1.Record(CorpusEntry{Prompt: "hello", Response: "world"})

	c2 := NewResponseCorpus(path, 100)
	if c2.Count() != 1 {
		t.Errorf("expected 1 entry after reload, got %d", c2.Count())
	}
}

func TestResponseCorpusStale(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_corpus4")
	defer os.RemoveAll(path)

	corpus := NewResponseCorpus(path, 100)
	corpus.Record(CorpusEntry{
		ID:        "stale-test",
		Prompt:    "old",
		Response:  "old",
		Timestamp: time.Now().AddDate(0, 0, -60),
	})
	corpus.Record(CorpusEntry{
		ID:        "fresh-test",
		Prompt:    "new",
		Response:  "new",
		Timestamp: time.Now(),
	})

	stale := corpus.StaleEntries(30)
	if len(stale) != 1 {
		t.Errorf("expected 1 stale entry, got %d", len(stale))
	}

	archived := corpus.ArchiveStale(30)
	if archived != 1 {
		t.Errorf("expected 1 archived, got %d", archived)
	}

	if corpus.Count() != 1 {
		t.Errorf("expected 1 entry after archive, got %d", corpus.Count())
	}
}
