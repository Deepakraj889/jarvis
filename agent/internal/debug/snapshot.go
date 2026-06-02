package debug

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
)

type TopGene struct {
	Kind        string  `json:"kind"`
	Description string  `json:"description"`
	Fitness     float64 `json:"fitness"`
}

type PoolSnapshot struct {
	Timestamp      time.Time      `json:"timestamp"`
	GeneCount      int            `json:"gene_count"`
	AvgFitness     float64        `json:"avg_fitness"`
	Diversity      float64        `json:"diversity"`
	NicheBreakdown map[string]int `json:"niche_breakdown"`
	TopGenes       []TopGene      `json:"top_genes"`
}

type Snapshotter struct {
	pool      *evolution.Pool
	path      string
	snapshots []PoolSnapshot
	mu        sync.Mutex
}

func NewSnapshotter(pool *evolution.Pool, path string) *Snapshotter {
	s := &Snapshotter{
		pool:      pool,
		path:      filepath.Join(path, "pool_snapshots"),
		snapshots: make([]PoolSnapshot, 0),
	}
	s.load()
	return s
}

func (s *Snapshotter) TakeSnapshot() PoolSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	population := s.pool.List("")
	nicheBreakdown := make(map[string]int)
	var totalFitness float64

	for _, g := range population {
		nicheBreakdown[g.Kind]++
		totalFitness += g.Fitness
	}

	var avgFitness float64
	if len(population) > 0 {
		avgFitness = totalFitness / float64(len(population))
	}

	diversity := s.calcDiversity(population, nicheBreakdown)

	topGenes := s.getTopGenes(population, 5)

	snapshot := PoolSnapshot{
		Timestamp:      time.Now(),
		GeneCount:      len(population),
		AvgFitness:     avgFitness,
		Diversity:      diversity,
		NicheBreakdown: nicheBreakdown,
		TopGenes:       topGenes,
	}

	s.snapshots = append(s.snapshots, snapshot)
	s.save()
	return snapshot
}

func (s *Snapshotter) Snapshots() []PoolSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]PoolSnapshot, len(s.snapshots))
	copy(result, s.snapshots)
	return result
}

func (s *Snapshotter) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked()
}

func (s *Snapshotter) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

func (s *Snapshotter) calcDiversity(population []*evolution.Gene, niches map[string]int) float64 {
	var sum, squaredSum int
	for _, count := range niches {
		sum += count
		squaredSum += count * count
	}

	if sum == 0 {
		return 0
	}

	return 1.0 - float64(squaredSum)/float64(sum*sum)
}

func (s *Snapshotter) getTopGenes(population []*evolution.Gene, n int) []TopGene {
	if len(population) == 0 {
		return nil
	}

	sorted := make([]*evolution.Gene, len(population))
	copy(sorted, population)

	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Fitness > sorted[i].Fitness {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	if n > len(sorted) {
		n = len(sorted)
	}

	result := make([]TopGene, n)
	for i := 0; i < n; i++ {
		result[i] = TopGene{
			Kind:        sorted[i].Kind,
			Description: sorted[i].Description,
			Fitness:     sorted[i].Fitness,
		}
	}
	return result
}

func (s *Snapshotter) saveLocked() error {
	os.MkdirAll(s.path, 0700)
	path := filepath.Join(s.path, "snapshots.json")

	data, err := json.MarshalIndent(s.snapshots, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func (s *Snapshotter) save() {
	s.saveLocked()
}

func (s *Snapshotter) loadLocked() error {
	path := filepath.Join(s.path, "snapshots.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var snapshots []PoolSnapshot
	if err := json.Unmarshal(data, &snapshots); err != nil {
		return err
	}

	s.snapshots = snapshots
	return nil
}

func (s *Snapshotter) load() {
	s.loadLocked()
}
