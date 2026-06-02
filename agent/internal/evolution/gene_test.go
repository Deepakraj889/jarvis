package evolution

import (
	"testing"
)

func TestNewPool(t *testing.T) {
	p := NewPool(1000)
	count := p.Count()
	if count == 0 {
		t.Fatal("expected seed genes to be loaded")
	}
	if count > 1000 {
		t.Errorf("pool count %d exceeds max 1000", count)
	}
	t.Logf("pool has %d seed genes", count)
}

func TestPoolAddAndGet(t *testing.T) {
	p := NewPool(1000)

	g := &Gene{
		Kind:        "test",
		Description: "test gene",
		Alleles:     map[string]interface{}{"key": "value"},
		Fitness:     1.0,
	}
	p.Add(g)

	all := p.List("test")
	if len(all) != 1 {
		t.Fatalf("expected 1 test gene, got %d", len(all))
	}

	got := p.Get(all[0].ID)
	if got == nil {
		t.Fatal("expected to get gene by ID")
	}
	if got.Description != "test gene" {
		t.Errorf("expected description 'test gene', got %s", got.Description)
	}
}

func TestPoolUpdateFitness(t *testing.T) {
	p := NewPool(1000)

	allGenes := p.List("")
	if len(allGenes) == 0 {
		t.Fatal("expected genes in pool")
	}

	gene := allGenes[0]
	initialFitness := gene.Fitness

	p.UpdateFitness(gene.ID, 0.2)
	updated := p.Get(gene.ID)
	if updated.Fitness <= initialFitness {
		t.Errorf("expected fitness to increase from %.2f, got %.2f", initialFitness, updated.Fitness)
	}
}

func TestPoolCull(t *testing.T) {
	p := NewPool(100)

	initialCount := p.Count()

	for i := 0; i < 10; i++ {
		p.Add(&Gene{
			Kind:        "test",
			Description: "test",
			Fitness:     float64(i) * 0.1,
		})
	}

	finalCount := p.Count()
	if finalCount != initialCount+10 {
		t.Errorf("expected %d genes (initial %d + 10), got %d", initialCount+10, initialCount, finalCount)
	}
}

func TestSeedGeneCount(t *testing.T) {
	genes := SeedGenes()
	if len(genes) == 0 {
		t.Fatal("expected seed genes")
	}

	kinds := map[string]int{}
	for _, g := range genes {
		kinds[g.Kind]++
	}

	expectedKinds := []string{"concern", "personality", "action", "curiosity", "habit", "tool_selection"}
	for _, k := range expectedKinds {
		if kinds[k] == 0 {
			t.Errorf("expected seed genes with kind %q", k)
		}
	}

	t.Logf("Seed genes by kind: %v", kinds)
}
