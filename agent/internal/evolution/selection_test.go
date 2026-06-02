package evolution

import (
	"math/rand"
	"testing"
	"time"
)

func TestSelectionTournament(t *testing.T) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	sel := NewSelection(rng)

	pop := []*Gene{
		{Fitness: 0.1, Alive: true},
		{Fitness: 0.5, Alive: true},
		{Fitness: 0.9, Alive: true},
	}

	winner := sel.Tournament(pop, 3)
	if winner == nil {
		t.Fatal("expected a winner")
	}
	if winner.Fitness < 0.5 {
		t.Errorf("expected high-fitness winner, got %.2f", winner.Fitness)
	}
}

func TestSelectionCrossover(t *testing.T) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	sel := NewSelection(rng)

	a := &Gene{
		Kind:    "test",
		Alleles: map[string]interface{}{"x": float64(1), "y": float64(2)},
		Fitness: 0.8,
	}
	b := &Gene{
		Kind:    "test",
		Alleles: map[string]interface{}{"x": float64(3), "z": float64(4)},
		Fitness: 0.6,
	}

	child := sel.Crossover(a, b)
	if child == nil {
		t.Fatal("expected child")
	}

	if child.Alleles["x"] == nil {
		t.Error("expected allele x from crossover")
	}
	if child.Alleles["z"] == nil {
		t.Error("expected allele z from b in child")
	}

	if child.Fitness != 0.7 {
		t.Errorf("expected average fitness 0.7, got %.2f", child.Fitness)
	}

	if len(child.Lineage) != 2 {
		t.Errorf("expected 2 lineage entries, got %d", len(child.Lineage))
	}
}

func TestSelectionMutate(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	sel := NewSelection(rng)

	gene := &Gene{
		Kind:    "test",
		Alleles: map[string]interface{}{"value": float64(1.0)},
		Fitness: 0.8,
	}

	mutated := sel.Mutate(gene)
	if mutated == nil {
		t.Fatal("expected mutated gene")
	}

	if mutated.Alleles["value"] == nil {
		t.Error("expected allele value to be preserved")
	}

	if mutated.Fitness == 0.8 {
		t.Log("fitness unchanged (possible with low mutation rate)")
	}
}

func TestSelectionCull(t *testing.T) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	sel := NewSelection(rng)

	pop := []*Gene{
		{Fitness: 0.1, Alive: true},
		{Fitness: 0.5, Alive: true},
		{Fitness: 0.9, Alive: true},
		{Fitness: 0.3, Alive: true},
		{Fitness: 0.7, Alive: true},
		{Fitness: 0.2, Alive: true},
	}

	remaining := sel.Cull(pop, 0.5)
	if len(remaining) != 3 {
		t.Errorf("expected 3 remaining after 50%% cull, got %d", len(remaining))
	}

	for _, g := range remaining {
		if g.Fitness < 0.3 {
			t.Errorf("expected culled gene with fitness %.2f to be removed, got %.2f", g.Fitness, g.Fitness)
		}
	}
}

func TestEffectiveFitness(t *testing.T) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	sel := NewSelection(rng)

	gene := &Gene{Fitness: 0.8}
	eff := sel.EffectiveFitness(gene, 10)
	if eff >= 0.8 {
		t.Errorf("expected effective fitness < 0.8 with token cost, got %.2f", eff)
	}

	effNoCost := sel.EffectiveFitness(gene, 0)
	if effNoCost != 0.8 {
		t.Errorf("expected effective fitness 0.8 with no cost, got %.2f", effNoCost)
	}
}

func TestBayesianUpdate(t *testing.T) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	sel := NewSelection(rng)

	positive := sel.BayesianUpdate(0.5, 1.0, 0.3)
	if positive <= 0.5 {
		t.Errorf("expected fitness to increase with positive feedback, got %.2f", positive)
	}

	negative := sel.BayesianUpdate(0.5, -1.0, 0.3)
	if negative >= 0.5 {
		t.Errorf("expected fitness to decrease with negative feedback, got %.2f", negative)
	}
}

func TestNewEngine(t *testing.T) {
	pool := NewPool(100)
	engine := NewEngine(pool)

	if engine == nil {
		t.Fatal("expected engine")
	}
	if engine.Generation() != 0 {
		t.Errorf("expected generation 0, got %d", engine.Generation())
	}
}

func TestEngineTick(t *testing.T) {
	pool := NewPool(100)
	engine := NewEngine(pool)

	initialCount := pool.Count()
	engine.Tick()

	if engine.Generation() != 1 {
		t.Errorf("expected generation 1, got %d", engine.Generation())
	}

	t.Logf("Initial: %d genes, After tick: %d genes", initialCount, pool.Count())
}

func TestEngineAvgFitness(t *testing.T) {
	pool := NewPool(100)
	engine := NewEngine(pool)

	avg := engine.AvgFitness()
	if avg <= 0 {
		t.Errorf("expected positive average fitness, got %.2f", avg)
	}
}

func TestEngineDiversity(t *testing.T) {
	pool := NewPool(100)
	engine := NewEngine(pool)

	diversity := engine.Diversity()
	if diversity < 0 || diversity > 1 {
		t.Errorf("expected diversity between 0 and 1, got %.2f", diversity)
	}
	t.Logf("Diversity: %.2f", diversity)
}

func TestEngineMultipleTicks(t *testing.T) {
	pool := NewPool(100)
	engine := NewEngine(pool)

	for i := 0; i < 10; i++ {
		engine.Tick()
	}

	if engine.Generation() != 10 {
		t.Errorf("expected generation 10, got %d", engine.Generation())
	}
	t.Logf("After 10 ticks: avg fitness=%.3f, diversity=%.3f", engine.AvgFitness(), engine.Diversity())
}

func TestLSHInsertAndHash(t *testing.T) {
	lsh := NewLSH(4)

	g1 := &Gene{Kind: "test", Alleles: map[string]interface{}{"x": float64(1)}}
	g2 := &Gene{Kind: "test", Alleles: map[string]interface{}{"x": float64(1)}}

	h1 := lsh.Hash(g1)
	h2 := lsh.Hash(g2)

	if h1 != h2 {
		t.Error("expected same hash for identical genes")
	}

	g3 := &Gene{Kind: "test", Alleles: map[string]interface{}{"x": float64(999)}}
	h3 := lsh.Hash(g3)

	if h1 == h3 {
		t.Log("same hash for different values (possible with hash collision)")
	}
}

func TestLSHNicheDetection(t *testing.T) {
	lsh := NewLSH(4)

	for i := 0; i < 10; i++ {
		g := &Gene{
			Kind:    "concern",
			Alleles: map[string]interface{}{"priority": float64(i)},
		}
		lsh.Insert(g)
	}

	for i := 0; i < 5; i++ {
		g := &Gene{
			Kind:    "personality",
			Alleles: map[string]interface{}{"strength": float64(i)},
		}
		lsh.Insert(g)
	}

	counts := lsh.NicheCounts()
	if len(counts) == 0 {
		t.Error("expected niche counts")
	}
	t.Logf("Niche counts: %v", counts)

	diversity := lsh.DiversityScore()
	if diversity < 0 || diversity > 1 {
		t.Errorf("expected diversity between 0 and 1, got %.2f", diversity)
	}
	t.Logf("LSH diversity: %.2f", diversity)
}

func TestTelemetryRecord(t *testing.T) {
	tele := NewTelemetry(100)

	geneID := newGeneID()
	tele.RecordWindowFocus(geneID, 8000)
	tele.RecordScroll(geneID, 80)
	tele.RecordCopyAction(geneID)
	tele.RecordCloseTiming(geneID, 10000)

	fitness := tele.HeuristicFitness(geneID)
	if fitness <= 0 {
		t.Errorf("expected positive heuristic fitness, got %.2f", fitness)
	}
	t.Logf("Heuristic fitness: %.2f", fitness)
}

func TestTelemetryEmpty(t *testing.T) {
	tele := NewTelemetry(100)

	fitness := tele.HeuristicFitness(newGeneID())
	if fitness != 0 {
		t.Errorf("expected 0 fitness for no signals, got %.2f", fitness)
	}
}

func TestTelemetryRecentSignals(t *testing.T) {
	tele := NewTelemetry(100)
	geneID := newGeneID()

	for i := 0; i < 10; i++ {
		tele.RecordCopyAction(geneID)
	}

	signals := tele.RecentSignals(geneID, 5)
	if len(signals) != 5 {
		t.Errorf("expected 5 recent signals, got %d", len(signals))
	}
}

func TestTelemetryMaxSignals(t *testing.T) {
	tele := NewTelemetry(5)
	geneID := newGeneID()

	for i := 0; i < 20; i++ {
		tele.Record(TelemetrySignal{GeneID: geneID, Type: "test"})
	}

	signals := tele.RecentSignals(geneID, 100)
	if len(signals) > 5 {
		t.Errorf("expected at most 5 signals, got %d", len(signals))
	}
}
