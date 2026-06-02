package evolution

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewMetaGene(t *testing.T) {
	gene := NewMetaGene()
	if gene == nil {
		t.Fatal("expected meta gene")
	}
	if gene.Kind != "meta_evolution" {
		t.Errorf("expected meta_evolution kind, got %s", gene.Kind)
	}
	if gene.Alleles["mutation_rate"] == nil {
		t.Error("expected mutation_rate allele")
	}
}

func TestMetaGeneFromGene(t *testing.T) {
	g := &Gene{
		Kind: "meta_evolution",
		Alleles: map[string]interface{}{
			"mutation_rate": float64(0.2),
		},
	}

	mg := MetaGeneFromGene(g)
	if mg == nil {
		t.Fatal("expected meta gene")
	}
	if mg.Kind != "meta_evolution" {
		t.Errorf("expected meta_evolution, got %s", mg.Kind)
	}
}

func TestEngineMetaTick(t *testing.T) {
	pool := NewPool(100)
	engine := NewEngine(pool)

	engine.MetaTick()
	t.Logf("MetaTick ran at generation %d", engine.Generation())
}

func TestHibernateUnused(t *testing.T) {
	pool := NewPool(100)
	initial := pool.Count()

	hibernated := pool.HibernateUnused(-1 * time.Hour)
	t.Logf("Hibernated %d genes (initial: %d)", hibernated, initial)
}

func TestPurgeArchived(t *testing.T) {
	pool := NewPool(100)
	initial := pool.Count()

	purged := pool.PurgeArchived(-1 * time.Hour)
	t.Logf("Purged %d genes (initial: %d)", purged, initial)
}

func TestReviveHibernating(t *testing.T) {
	pool := NewPool(100)

	genes := pool.List("")
	if len(genes) == 0 {
		t.Fatal("expected genes")
	}

	gene := genes[0]
	gene.Status = "hibernating"

	pool.Revive(gene.ID)
	revived := pool.Get(gene.ID)

	if revived == nil {
		t.Fatal("expected gene to exist after revive")
	}
	if revived.Status == "hibernating" {
		t.Error("expected status to change from hibernating")
	}
}

func TestTouchGene(t *testing.T) {
	pool := NewPool(100)

	genes := pool.List("")
	if len(genes) == 0 {
		t.Fatal("expected genes")
	}

	gene := genes[0]
	initialTime := gene.LastUsed

	pool.Touch(gene.ID)
	updated := pool.Get(gene.ID)
	if updated == nil {
		t.Fatal("gene should exist after touch")
	}
	t.Logf("LastUsed changed from %v to %v", initialTime, updated.LastUsed)
}

func TestGeneStatusField(t *testing.T) {
	gene := &Gene{
		Kind:   "test",
		Status: "active",
	}

	if gene.Status != "active" {
		t.Errorf("expected active, got %s", gene.Status)
	}

	gene.Status = "hibernating"
	if gene.Status != "hibernating" {
		t.Errorf("expected hibernating, got %s", gene.Status)
	}
}

func TestMetaEvolutionPersistence(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_meta_persist")
	defer os.RemoveAll(path)

	pool := NewPool(100)
	for i := 0; i < 5; i++ {
		pool.Add(&Gene{
			Kind:    "test",
			Alleles: map[string]interface{}{"val": float64(i)},
			Fitness: float64(i) * 0.2,
		})
	}
	t.Logf("Pool has %d genes for meta evolution tests", pool.Count())
}
