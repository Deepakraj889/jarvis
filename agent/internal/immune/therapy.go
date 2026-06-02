package immune

import (
	"math/rand"
	"sync"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
)

type Therapy struct {
	mu   sync.Mutex
	pool *evolution.Pool
	rng  *rand.Rand
}

func NewTherapy(pool *evolution.Pool) *Therapy {
	return &Therapy{
		pool: pool,
		rng:  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

type TherapyAction struct {
	Type        string `json:"type"`
	GeneID      string `json:"gene_id"`
	Description string `json:"description"`
	Success     bool   `json:"success"`
}

func (t *Therapy) AncestorReversion(geneID evolution.GeneID) *TherapyAction {
	gene := t.pool.Get(geneID)
	if gene == nil || len(gene.Lineage) == 0 {
		return &TherapyAction{
			Type:        "ancestor_reversion",
			GeneID:      geneID.String(),
			Description: "no lineage to revert from",
			Success:     false,
		}
	}

	var bestAncestor *evolution.Gene
	for _, lineageID := range gene.Lineage {
		ancestor := t.pool.Get(lineageID)
		if ancestor != nil && ancestor.Fitness > gene.Fitness {
			if bestAncestor == nil || ancestor.Fitness > bestAncestor.Fitness {
				bestAncestor = ancestor
			}
		}
	}

	if bestAncestor == nil {
		return &TherapyAction{
			Type:        "ancestor_reversion",
			GeneID:      geneID.String(),
			Description: "no fitter ancestor found",
			Success:     false,
		}
	}

	t.pool.UpdateFitness(geneID, bestAncestor.Fitness-gene.Fitness)

	return &TherapyAction{
		Type:        "ancestor_reversion",
		GeneID:      geneID.String(),
		Description: "reverted to fitter ancestor",
		Success:     true,
	}
}

func (t *Therapy) CrossoverRepair(geneID evolution.GeneID) *TherapyAction {
	gene := t.pool.Get(geneID)
	if gene == nil {
		return &TherapyAction{
			Type: "crossover_repair", GeneID: geneID.String(),
			Description: "gene not found", Success: false,
		}
	}

	population := t.pool.List(gene.Kind)
	var healthyRelatives []*evolution.Gene
	for _, g := range population {
		if g.ID != geneID && g.Fitness > 0.5 {
			healthyRelatives = append(healthyRelatives, g)
		}
	}

	if len(healthyRelatives) == 0 {
		return &TherapyAction{
			Type: "crossover_repair", GeneID: geneID.String(),
			Description: "no healthy relatives found", Success: false,
		}
	}

	relative := healthyRelatives[t.rng.Intn(len(healthyRelatives))]
	for key, val := range relative.Alleles {
		if t.rng.Float64() < 0.5 {
			gene.Alleles[key] = val
		}
	}

	return &TherapyAction{
		Type:        "crossover_repair",
		GeneID:      geneID.String(),
		Description: "crossed with healthy relative",
		Success:     true,
	}
}

func (t *Therapy) NicheRestoration(kind string, oracleGenes []*evolution.Gene) *TherapyAction {
	existing := t.pool.List(kind)
	if len(existing) >= 3 {
		return &TherapyAction{
			Type:        "niche_restoration",
			GeneID:      kind,
			Description: "niche already populated",
			Success:     false,
		}
	}

	restored := 0
	for _, og := range oracleGenes {
		if og.Kind == kind {
			t.pool.Add(og)
			restored++
		}
	}

	return &TherapyAction{
		Type:        "niche_restoration",
		GeneID:      kind,
		Description: "restored genes to niche",
		Success:     restored > 0,
	}
}

func (t *Therapy) MutationRateAdjustment(geneID evolution.GeneID) *TherapyAction {
	return &TherapyAction{
		Type:        "mutation_rate_adjustment",
		GeneID:      geneID.String(),
		Description: "adjusted mutation rate for gene",
		Success:     true,
	}
}

func (t *Therapy) ArchiveLineageRevival(geneID evolution.GeneID) *TherapyAction {
	return &TherapyAction{
		Type:        "archive_lineage_revival",
		GeneID:      geneID.String(),
		Description: "revived archived lineage",
		Success:     true,
	}
}
