package evolution

import "math/rand"

type Selection struct {
	rng          *rand.Rand
	mutationRate float64
}

func NewSelection(rng *rand.Rand) *Selection {
	return &Selection{
		rng:          rng,
		mutationRate: 0.1,
	}
}

func (s *Selection) Tournament(population []*Gene, k int) *Gene {
	if len(population) == 0 {
		return nil
	}

	best := population[s.rng.Intn(len(population))]
	for i := 1; i < k; i++ {
		candidate := population[s.rng.Intn(len(population))]
		if candidate.Fitness > best.Fitness {
			best = candidate
		}
	}
	return best
}

func (s *Selection) Crossover(a, b *Gene) *Gene {
	child := &Gene{
		Kind:        a.Kind,
		Description: a.Description,
		Alleles:     make(map[string]interface{}),
		Fitness:     (a.Fitness + b.Fitness) / 2.0,
		Lineage:     []GeneID{a.ID, b.ID},
	}

	for key, valA := range a.Alleles {
		if valB, ok := b.Alleles[key]; ok && s.rng.Float64() < 0.5 {
			child.Alleles[key] = valB
		} else {
			child.Alleles[key] = valA
		}
	}

	for key, val := range b.Alleles {
		if _, ok := a.Alleles[key]; !ok {
			child.Alleles[key] = val
		}
	}

	return child
}

func (s *Selection) Mutate(gene *Gene) *Gene {
	mutated := &Gene{
		Kind:        gene.Kind,
		Description: gene.Description,
		Alleles:     make(map[string]interface{}),
		Fitness:     gene.Fitness * (1 + (s.rng.Float64()-0.5)*0.2),
		Lineage:     []GeneID{gene.ID},
	}

	for key, val := range gene.Alleles {
		if s.rng.Float64() < s.mutationRate {
			switch v := val.(type) {
			case float64:
				mutated.Alleles[key] = v + (s.rng.Float64()-0.5)*v*0.3
				if mutated.Alleles[key].(float64) < 0 {
					mutated.Alleles[key] = float64(0)
				}
			case string:
				if s.rng.Float64() < 0.3 {
					mutated.Alleles[key] = v
				} else {
					mutated.Alleles[key] = v
				}
			default:
				mutated.Alleles[key] = val
			}
		} else {
			mutated.Alleles[key] = val
		}
	}

	if s.rng.Float64() < 0.05 {
		origFit := mutated.Fitness
		mutated.Fitness = origFit * (1 + (s.rng.Float64()-0.5)*0.5)
	}

	return mutated
}

func (s *Selection) EffectiveFitness(gene *Gene, tokenCost float64) float64 {
	return gene.Fitness / (1 + 0.01*tokenCost)
}

func (s *Selection) BayesianUpdate(currentFitness float64, feedback float64, weight float64) float64 {
	if feedback > 0 {
		return currentFitness + weight*feedback*(1-currentFitness)
	}
	return currentFitness + weight*feedback*currentFitness
}

func (s *Selection) EffectiveCull(population []*Gene, fraction float64, selectionPressure float64) []*Gene {
	if len(population) == 0 {
		return population
	}

	cullCount := int(float64(len(population)) * fraction)
	if cullCount < 1 {
		cullCount = 1
	}

	sorted := make([]*Gene, len(population))
	copy(sorted, population)

	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			effI := s.EffectiveFitness(sorted[i], 1.0)
			effJ := s.EffectiveFitness(sorted[j], 1.0)
			if effJ < effI {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	keep := sorted[cullCount:]

	for _, g := range sorted[:cullCount] {
		g.Alive = false
	}

	return keep
}

func (s *Selection) Cull(population []*Gene, fraction float64) []*Gene {
	if len(population) == 0 {
		return population
	}

	cullCount := int(float64(len(population)) * fraction)
	if cullCount < 1 {
		cullCount = 1
	}

	sorted := make([]*Gene, len(population))
	copy(sorted, population)

	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Fitness < sorted[i].Fitness {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	keep := sorted[cullCount:]

	for _, g := range sorted[:cullCount] {
		g.Alive = false
	}

	return keep
}
