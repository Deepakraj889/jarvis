package evolution

import (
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

	population := e.pool.List("")
	if len(population) < 3 {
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

	alive = e.selection.Cull(alive, 0.1)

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
