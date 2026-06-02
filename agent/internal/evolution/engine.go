package evolution

import (
	"math"
	"math/rand"
	"sync"
	"time"
)

type Engine struct {
	mu                sync.Mutex
	pool              *Pool
	selection         *Selection
	rng               *rand.Rand
	generation        int
	mutationRate      float64
	crossoverRate     float64
	selectionPressure float64
	maxPopulation     int
}

func NewEngine(pool *Pool) *Engine {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	return &Engine{
		pool:              pool,
		selection:         NewSelection(rng),
		rng:               rng,
		generation:        0,
		mutationRate:      0.1,
		crossoverRate:     0.3,
		selectionPressure: 0.8,
		maxPopulation:     1000,
	}
}

func (e *Engine) Tick() {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.generation > 0 && e.generation%100 == 0 {
		e.metaTickLocked()
	}

	population := e.pool.List("")
	if len(population) < 3 {
		e.generation++
		return
	}

	e.generation++

	alive := make([]*Gene, 0, len(population))
	for _, g := range population {
		if g.Alive {
			alive = append(alive, g)
		}
	}

	if len(alive) < 2 {
		return
	}

	alive = e.selection.EffectiveCull(alive, 0.1, e.selectionPressure)

	tournamentK := 3
	if tournamentK > len(alive) {
		tournamentK = len(alive)
	}

	parentA := e.selection.Tournament(alive, tournamentK)
	parentB := e.selection.Tournament(alive, tournamentK)
	if parentA == nil || parentB == nil {
		return
	}

	var child *Gene
	if e.rng.Float64() < e.crossoverRate {
		child = e.selection.Crossover(parentA, parentB)
		if e.rng.Float64() < e.mutationRate {
			child = e.selection.Mutate(child)
		}
	} else {
		if e.rng.Float64() < 0.5 {
			child = e.selection.Mutate(parentA)
		} else {
			child = e.selection.Mutate(parentB)
		}
	}

	e.pool.Add(child)

	if e.generation > 0 && e.generation%10 == 0 {
		threshold := 60 * 24 * time.Hour
		thresholdShort := 30 * 24 * time.Hour
		e.pool.HibernateUnused(threshold)
		e.pool.PurgeArchived(thresholdShort)
	}
}

func (e *Engine) MetaTick() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.metaTickLocked()
}

func (e *Engine) metaTickLocked() {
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

	currentFitness := e.AvgFitnessLocked()
	diversity := e.DiversityLocked()

	for _, g := range population {
		mutRate, _ := g.Alleles["mutation_rate"].(float64)
		crossRate, _ := g.Alleles["crossover_rate"].(float64)
		selPressure, _ := g.Alleles["selection_pressure"].(float64)

		if diversity < 0.3 {
			mutRate = math.Min(mutRate*1.15, 0.5)
		}

		avgFitness := currentFitness
		if avgFitness < 0.4 && avgFitness > 0 {
			crossRate = math.Min(crossRate*1.1, 0.8)
		}

		if len(e.pool.List("")) < 5 {
			selPressure = math.Max(selPressure*0.95, 0.3)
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

	e.generation++
}

func (e *Engine) Generation() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.generation
}

func (e *Engine) AvgFitness() float64 {
	population := e.pool.List("")
	if len(population) == 0 {
		return 0
	}

	var total float64
	for _, g := range population {
		total += g.Fitness
	}
	return total / float64(len(population))
}

func (e *Engine) Diversity() float64 {
	population := e.pool.List("")
	if len(population) < 2 {
		return 0
	}

	niches := make(map[string]int)
	for _, g := range population {
		niches[g.Kind]++
	}

	var sum int
	var squaredSum int
	for _, count := range niches {
		sum += count
		squaredSum += count * count
	}

	if sum == 0 {
		return 0
	}

	return 1.0 - float64(squaredSum)/float64(sum*sum)
}

func (e *Engine) SetMutationRate(rate float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.mutationRate = rate
}

func (e *Engine) SetCrossoverRate(rate float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.crossoverRate = rate
}

func (e *Engine) AvgFitnessLocked() float64 {
	population := e.pool.List("")
	if len(population) == 0 {
		return 0
	}

	var total float64
	for _, g := range population {
		total += g.Fitness
	}
	total /= float64(len(population))

	return total
}

func (e *Engine) DiversityLocked() float64 {
	population := e.pool.List("")
	if len(population) < 2 {
		return 0
	}

	niches := make(map[string]int)
	for _, g := range population {
		niches[g.Kind]++
	}

	var sum int
	var squaredSum int
	for _, count := range niches {
		sum += count
		squaredSum += count * count
	}

	if sum == 0 {
		return 0
	}

	return 1.0 - float64(squaredSum)/float64(sum*sum)
}
