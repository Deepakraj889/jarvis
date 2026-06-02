package evolution

import (
	"testing"
)

func TestNewPhylogeny(t *testing.T) {
	p := NewPool(100)
	ph := NewPhylogeny(p)
	if ph == nil {
		t.Fatal("expected non-nil phylogeny")
	}
}

func TestPhylogenyLineage(t *testing.T) {
	p := NewPool(100)

	g1 := &Gene{Kind: "test", Description: "gen1", Alleles: map[string]interface{}{"v": float64(1)}}
	g2 := &Gene{Kind: "test", Description: "gen2", Alleles: map[string]interface{}{"v": float64(2)}, Lineage: nil}
	g3 := &Gene{Kind: "test", Description: "gen3", Alleles: map[string]interface{}{"v": float64(3)}, Lineage: nil}

	p.Add(g1)
	g1.Lineage = []GeneID{}

	g2.Lineage = []GeneID{g1.ID}
	p.Add(g2)

	g3.Lineage = []GeneID{g2.ID}
	p.Add(g3)

	ph := NewPhylogeny(p)

	lineage := ph.Lineage(g3.ID)
	if len(lineage) == 0 {
		t.Fatal("expected non-empty lineage")
	}

	if lineage[0].Description != "gen1" {
		t.Errorf("expected root gen1, got %s", lineage[0].Description)
	}
}

func TestPhylogenyAncestors(t *testing.T) {
	p := NewPool(100)

	g1 := &Gene{Kind: "test", Description: "anc1", Alleles: map[string]interface{}{"v": float64(1)}}
	g2 := &Gene{Kind: "test", Description: "anc2", Alleles: map[string]interface{}{"v": float64(2)}, Lineage: nil}
	g3 := &Gene{Kind: "test", Description: "child", Alleles: map[string]interface{}{"v": float64(3)}, Lineage: nil}

	p.Add(g1)
	g1.Lineage = []GeneID{}
	g2.Lineage = []GeneID{g1.ID}
	p.Add(g2)
	g3.Lineage = []GeneID{g2.ID}
	p.Add(g3)

	ph := NewPhylogeny(p)

	ancestors := ph.Ancestors(g3.ID, 1)
	if len(ancestors) != 1 {
		t.Fatalf("expected 1 ancestor, got %d", len(ancestors))
	}
	if ancestors[0].Description != "anc2" {
		t.Errorf("expected anc2, got %s", ancestors[0].Description)
	}

	ancestors = ph.Ancestors(g3.ID, 2)
	if len(ancestors) != 2 {
		t.Fatalf("expected 2 ancestors, got %d", len(ancestors))
	}

	ancestors = ph.Ancestors(g1.ID, 5)
	if len(ancestors) != 0 {
		t.Errorf("expected 0 ancestors for root, got %d", len(ancestors))
	}
}

func TestPhylogenyDescendants(t *testing.T) {
	p := NewPool(100)

	g1 := &Gene{Kind: "test", Description: "parent", Alleles: map[string]interface{}{"v": float64(1)}}
	p.Add(g1)
	g1.Lineage = []GeneID{}

	g2 := &Gene{Kind: "test", Description: "child1", Alleles: map[string]interface{}{"v": float64(2)}, Lineage: []GeneID{g1.ID}}
	p.Add(g2)

	g3 := &Gene{Kind: "test", Description: "child2", Alleles: map[string]interface{}{"v": float64(3)}, Lineage: []GeneID{g1.ID}}
	p.Add(g3)

	ph := NewPhylogeny(p)
	desc := ph.Descendants(g1.ID)
	if len(desc) != 2 {
		t.Fatalf("expected 2 descendants, got %d", len(desc))
	}
}

func TestPhylogenyMostInfluential(t *testing.T) {
	p := NewPool(100)

	g1 := &Gene{Kind: "test", Description: "root1", Alleles: map[string]interface{}{"v": float64(1)}}
	g2 := &Gene{Kind: "test", Description: "root2", Alleles: map[string]interface{}{"v": float64(2)}}
	g3 := &Gene{Kind: "test", Description: "branch1", Alleles: map[string]interface{}{"v": float64(3)}}
	g4 := &Gene{Kind: "test", Description: "leaf1", Alleles: map[string]interface{}{"v": float64(4)}}
	g5 := &Gene{Kind: "test", Description: "leaf2", Alleles: map[string]interface{}{"v": float64(5)}}

	p.Add(g1)
	g1.Lineage = []GeneID{}
	p.Add(g2)
	g2.Lineage = []GeneID{}
	p.Add(g3)
	g3.Lineage = []GeneID{g1.ID}
	p.Add(g4)
	g4.Lineage = []GeneID{g1.ID}
	p.Add(g5)
	g5.Lineage = []GeneID{g2.ID}

	ph := NewPhylogeny(p)
	influential := ph.MostInfluential(2)
	if len(influential) != 2 {
		t.Fatalf("expected 2 influential genes, got %d", len(influential))
	}

	if influential[0].Description != "root1" {
		t.Errorf("expected root1 as most influential, got %s", influential[0].Description)
	}
}
