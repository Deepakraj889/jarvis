package evolution

import (
	"encoding/hex"
	"math/rand"
	"sync"
	"time"
)

type GeneID [16]byte

func (id GeneID) String() string {
	return hex.EncodeToString(id[:])
}

type Gene struct {
	ID             GeneID                 `json:"id"`
	Kind           string                 `json:"kind"`
	Description    string                 `json:"description"`
	Alleles        map[string]interface{} `json:"alleles"`
	Fitness        float64                `json:"fitness"`
	LifetimeTrials int                    `json:"lifetime_trials"`
	Birth          time.Time              `json:"birth"`
	LastUsed       time.Time              `json:"last_used"`
	Status         string                 `json:"status"`
	Alive          bool                   `json:"alive"`
	Lineage        []GeneID               `json:"lineage,omitempty"`
}

type Pool struct {
	mu       sync.RWMutex
	genes    []*Gene
	maxGenes int
	rng      *rand.Rand
}

func NewPool(maxGenes int) *Pool {
	pool := &Pool{
		maxGenes: maxGenes,
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	now := time.Now()
	seed := SeedGenes()
	for _, g := range seed {
		if len(pool.genes) >= maxGenes {
			break
		}
		g.Alive = true
		g.Birth = now
		g.LastUsed = now
		g.Status = "active"
		pool.genes = append(pool.genes, g)
	}

	return pool
}

func (p *Pool) Add(g *Gene) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.genes) >= p.maxGenes {
		p.cull()
	}

	g.ID = newGeneID()
	now := time.Now()
	g.Birth = now
	g.LastUsed = now
	g.Status = "active"
	g.Alive = true
	p.genes = append(p.genes, g)
}

func (p *Pool) Get(id GeneID) *Gene {
	p.mu.RLock()
	defer p.mu.RUnlock()

	for _, g := range p.genes {
		if g.ID == id && g.Alive {
			return g
		}
	}
	return nil
}

func (p *Pool) List(kind string) []*Gene {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var result []*Gene
	for _, g := range p.genes {
		if g.Alive && (kind == "" || g.Kind == kind) {
			result = append(result, g)
		}
	}
	return result
}

func (p *Pool) UpdateFitness(id GeneID, delta float64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, g := range p.genes {
		if g.ID == id && g.Alive {
			g.Fitness += delta
			g.LifetimeTrials++
			g.LastUsed = time.Now()
			if g.Fitness < 0 {
				g.Fitness = 0
			}
			return
		}
	}
}

func (p *Pool) Touch(id GeneID) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, g := range p.genes {
		if g.ID == id && g.Alive {
			g.LastUsed = time.Now()
			return
		}
	}
}

func (p *Pool) Revive(id GeneID) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, g := range p.genes {
		if g.ID == id && g.Status == "hibernating" {
			g.Status = "active"
			g.Alive = true
			g.LastUsed = time.Now()
			return true
		}
	}
	return false
}

func (p *Pool) Count() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	count := 0
	for _, g := range p.genes {
		if g.Alive {
			count++
		}
	}
	return count
}

func (p *Pool) cull() {
	lowest := 0
	for i := 1; i < len(p.genes); i++ {
		if p.genes[i].Fitness < p.genes[lowest].Fitness {
			lowest = i
		}
	}
	p.genes[lowest].Alive = false
}

func newGeneID() GeneID {
	var id GeneID
	rand.Read(id[:])
	return id
}

func NewGeneIDFromBytes(b []byte) GeneID {
	var id GeneID
	copy(id[:], b)
	return id
}
