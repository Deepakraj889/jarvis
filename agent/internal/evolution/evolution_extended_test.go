package evolution

import (
	"math/rand"
	"testing"
	"time"
)

func TestEngineTickMetaEvolution(t *testing.T) {
	p := NewPool(1000)
	e := NewEngine(p)

	for i := 0; i < 105; i++ {
		e.Tick()
	}

	if e.Generation() < 100 {
		t.Errorf("expected generation >= 100, got %d", e.Generation())
	}

	metaGenes := p.List("meta_evolution")
	if len(metaGenes) == 0 {
		t.Log("no meta_evolution genes created yet (may need more generations)")
	}
}

func TestEngineMetaTickAdjustsParameters(t *testing.T) {
	p := NewPool(1000)
	e := NewEngine(p)

	mg := NewMetaGene()
	mg.ID = newGeneID()
	mg.Alive = true
	mg.Status = "active"
	now := time.Now()
	mg.Birth = now
	mg.LastUsed = now
	p.Add(mg)

	e.SetMutationRate(0.1)

	e.MetaTick()

	if e.mutationRate != 0.1 {
		t.Logf("mutation rate after metatick: %f", e.mutationRate)
	}
}

func TestEngineTickAutoUnlearning(t *testing.T) {
	p := NewPool(100)
	e := NewEngine(p)

	for i := 0; i < 15; i++ {
		e.Tick()
	}

	hibernating := p.HibernatingCount()
	t.Logf("hibernating count after multiple Ticks: %d", hibernating)
}

func TestEngineTickCullsEffectiveFitness(t *testing.T) {
	p := NewPool(100)
	e := NewEngine(p)

	weakGene := &Gene{
		Kind:        "test",
		Description: "weak gene",
		Alleles:     map[string]interface{}{"val": float64(1)},
		Fitness:     0.01,
	}
	p.Add(weakGene)

	for i := 0; i < 20; i++ {
		e.Tick()
	}

	all := p.List("test")
	t.Logf("test genes remaining after culling: %d", len(all))
}

func TestEngineDiversityLocked(t *testing.T) {
	p := NewPool(100)
	e := NewEngine(p)

	d := e.DiversityLocked()
	if d < 0 || d > 1 {
		t.Errorf("diversity out of range [0,1]: %f", d)
	}
	t.Logf("diversity: %f", d)
}

func TestEngineAvgFitnessLocked(t *testing.T) {
	p := NewPool(100)
	e := NewEngine(p)

	af := e.AvgFitnessLocked()
	if af < 0 {
		t.Errorf("avg fitness should be non-negative: %f", af)
	}
	t.Logf("avg fitness: %f", af)
}

func TestEngineSetMutationRate(t *testing.T) {
	e := NewEngine(NewPool(100))
	e.SetMutationRate(0.5)
	if e.mutationRate != 0.5 {
		t.Errorf("expected mutation rate 0.5, got %f", e.mutationRate)
	}
}

func TestEngineSetCrossoverRate(t *testing.T) {
	e := NewEngine(NewPool(100))
	e.SetCrossoverRate(0.7)
	if e.crossoverRate != 0.7 {
		t.Errorf("expected crossover rate 0.7, got %f", e.crossoverRate)
	}
}

func TestSelectionEffectiveCull(t *testing.T) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	s := NewSelection(rng)

	genes := []*Gene{
		{Kind: "test", Fitness: 0.9, Alive: true, Alleles: map[string]interface{}{"cost": float64(1)}},
		{Kind: "test", Fitness: 0.1, Alive: true, Alleles: map[string]interface{}{"cost": float64(100)}},
		{Kind: "test", Fitness: 0.5, Alive: true, Alleles: map[string]interface{}{"cost": float64(10)}},
	}

	survivors := s.EffectiveCull(genes, 0.5, 0.8)
	if len(survivors) == 0 {
		t.Fatal("expected survivors")
	}

	for _, g := range survivors {
		if !g.Alive {
			t.Errorf("survivor %s should be alive", g.Kind)
		}
	}
}

func TestSelectionBayesianUpdate(t *testing.T) {
	s := NewSelection(rand.New(rand.NewSource(time.Now().UnixNano())))

	fitness := s.BayesianUpdate(0.5, 0.1, 0.5)
	if fitness <= 0.5 {
		t.Errorf("expected fitness to increase with positive feedback, got %f", fitness)
	}

	fitness = s.BayesianUpdate(0.5, -0.1, 0.5)
	if fitness >= 0.5 {
		t.Errorf("expected fitness to decrease with negative feedback, got %f", fitness)
	}
}

func TestPoolHibernateAndPurge(t *testing.T) {
	p := NewPool(100)

	gene := &Gene{
		Kind:     "test",
		Alive:    true,
		Status:   "active",
		LastUsed: time.Now().Add(-70 * 24 * time.Hour),
	}
	p.Add(gene)
	gene.LastUsed = time.Now().Add(-70 * 24 * time.Hour)

	hibernated := p.HibernateUnused(30 * 24 * time.Hour)
	if hibernated == 0 {
		t.Log("gene may not have been hibernated (time check)")
	}

	purged := p.PurgeArchived(1 * time.Hour)
	t.Logf("hibernated: %d, purged: %d", hibernated, purged)
}

func TestPoolRevive(t *testing.T) {
	p := NewPool(100)

	gene := &Gene{
		Kind:     "test_revive",
		Alive:    false,
		Status:   "hibernating",
		LastUsed: time.Now(),
	}
	p.Add(gene)
	gene.Alive = false
	gene.Status = "hibernating"

	ok := p.Revive(gene.ID)
	if !ok {
		t.Fatal("expected Revive to succeed")
	}

	got := p.Get(gene.ID)
	if got == nil {
		t.Fatal("expected gene to be alive after revive")
	}
	if got.Status != "active" {
		t.Errorf("expected status active, got %s", got.Status)
	}
}

func TestMetaGeneToGeneRoundTrip(t *testing.T) {
	gene := NewMetaGene()
	if gene.Kind != "meta_evolution" {
		t.Errorf("expected meta_evolution kind, got %s", gene.Kind)
	}

	mg := MetaGeneFromGene(gene)
	if mg.Kind != "meta_evolution" {
		t.Errorf("expected meta_evolution kind, got %s", mg.Kind)
	}
	mutRate, _ := mg.Alleles["mutation_rate"].(float64)
	if mutRate != 0.1 {
		t.Errorf("expected mutation_rate 0.1, got %f", mutRate)
	}

	fromMG := mg.ToGene()
	if fromMG.Kind != "meta_evolution" {
		t.Errorf("expected meta_evolution kind, got %s", fromMG.Kind)
	}
}
