package evolution

import (
	"math"
	"time"
)

type MetaGene struct {
	Kind    string                 `json:"kind"`
	Alleles map[string]interface{} `json:"alleles"`
}

func NewMetaGene() *Gene {
	return &Gene{
		Kind: "meta_evolution",
		Alleles: map[string]interface{}{
			"mutation_rate":      float64(0.1),
			"crossover_rate":     float64(0.3),
			"selection_pressure": float64(0.8),
		},
	}
}

func MetaGeneFromGene(g *Gene) *MetaGene {
	return &MetaGene{
		Kind:    g.Kind,
		Alleles: g.Alleles,
	}
}

func (mg *MetaGene) ToGene() *Gene {
	return &Gene{
		Kind:    mg.Kind,
		Alleles: mg.Alleles,
	}
}

func (e *Engine) MetaTick() {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.generation == 0 || e.generation%100 != 0 {
		return
	}

	population := e.pool.List("meta_evolution")

	if len(population) == 0 {
		mg := NewMetaGene()
		mg.ID = newGeneID()
		now := time.Now()
		mg.Birth = now
		mg.LastUsed = now
		mg.Status = "active"
		mg.Alive = true
		e.pool.Add(mg)
		return
	}

	currentFitness := e.AvgFitness()
	diversity := e.Diversity()

	for _, g := range population {
		mutRate, _ := g.Alleles["mutation_rate"].(float64)
		crossRate, _ := g.Alleles["crossover_rate"].(float64)
		selPressure, _ := g.Alleles["selection_pressure"].(float64)

		if diversity < 0.2 {
			mutRate = math.Min(mutRate*1.2, 0.5)
		} else if diversity > 0.8 {
			mutRate = math.Max(mutRate*0.9, 0.01)
		}

		if currentFitness < 0.3 {
			crossRate = math.Min(crossRate*1.1, 0.8)
		}

		if currentFitness > 0.7 {
			selPressure = math.Min(selPressure*1.05, 1.0)
		}

		g.Alleles["mutation_rate"] = mutRate
		g.Alleles["crossover_rate"] = crossRate
		g.Alleles["selection_pressure"] = selPressure
		g.LastUsed = time.Now()
	}

	if len(population) > 0 {
		best := population[0]
		for _, g := range population[1:] {
			if g.Fitness > best.Fitness {
				best = g
			}
		}
		if mutRate, ok := best.Alleles["mutation_rate"].(float64); ok {
			e.mutationRate = mutRate
		}
		if crossRate, ok := best.Alleles["crossover_rate"].(float64); ok {
			e.crossoverRate = crossRate
		}
		if selPressure, ok := best.Alleles["selection_pressure"].(float64); ok {
			e.selectionPressure = selPressure
		}
	}
}
