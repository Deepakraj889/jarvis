package identity

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Commitment struct {
	ID          string    `json:"id"`
	Statement   string    `json:"statement"`
	Source      string    `json:"source"`
	Created     time.Time `json:"created"`
	LastHonored time.Time `json:"last_honored"`
	HonorCount  int       `json:"honor_count"`
	BreakCount  int       `json:"break_count"`
	Consistency float64   `json:"consistency"`
	Weight      float64   `json:"weight"`
	Active      bool      `json:"active"`
	Category    string    `json:"category"`
}

type Graph struct {
	mu             sync.RWMutex
	commitments    map[string]*Commitment
	reinforcements map[[2]string]float64
	path           string
}

func NewGraph(storagePath string) *Graph {
	g := &Graph{
		commitments:    make(map[string]*Commitment),
		reinforcements: make(map[[2]string]float64),
		path:           filepath.Join(storagePath, "commitments.json"),
	}
	g.load()
	return g
}

func (g *Graph) Add(statement, source, category string, weight float64) *Commitment {
	g.mu.Lock()
	defer g.mu.Unlock()

	c := &Commitment{
		ID:          statement,
		Statement:   statement,
		Source:      source,
		Created:     time.Now(),
		Consistency: 1.0,
		Weight:      weight,
		Active:      true,
		Category:    category,
	}

	g.commitments[c.ID] = c
	g.save()
	return c
}

func (g *Graph) Honor(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	c, ok := g.commitments[id]
	if !ok || !c.Active {
		return
	}

	c.HonorCount++
	c.LastHonored = time.Now()
	c.Consistency = float64(c.HonorCount) / float64(c.HonorCount+c.BreakCount+1)
}

func (g *Graph) Break(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	c, ok := g.commitments[id]
	if !ok || !c.Active {
		return
	}

	c.BreakCount++
	c.Consistency = float64(c.HonorCount) / float64(c.HonorCount+c.BreakCount+1)

	if c.Consistency < 0.1 && c.BreakCount > 5 {
		c.Active = false
	}
}

func (g *Graph) AddReinforcement(a, b string, strength float64) {
	g.mu.Lock()
	defer g.mu.Unlock()

	key := [2]string{a, b}
	if a > b {
		key = [2]string{b, a}
	}
	g.reinforcements[key] = strength
}

func (g *Graph) Get(id string) *Commitment {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.commitments[id]
}

func (g *Graph) List(activeOnly bool) []*Commitment {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var result []*Commitment
	for _, c := range g.commitments {
		if activeOnly && !c.Active {
			continue
		}
		result = append(result, c)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Consistency < result[j].Consistency
	})

	return result
}

func (g *Graph) TopCommitments(n int) []*Commitment {
	all := g.List(true)
	sort.Slice(all, func(i, j int) bool {
		return all[i].Weight*all[i].Consistency > all[j].Weight*all[j].Consistency
	})
	if n > len(all) {
		n = len(all)
	}
	return all[:n]
}

func (g *Graph) Count() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.commitments)
}

func (g *Graph) ActiveCount() int {
	count := 0
	for _, c := range g.commitments {
		if c.Active {
			count++
		}
	}
	return count
}

func (g *Graph) load() {
	data, err := os.ReadFile(g.path)
	if err != nil {
		return
	}

	var raw struct {
		Commitments    map[string]*Commitment `json:"commitments"`
		Reinforcements map[string]float64     `json:"reinforcements"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return
	}

	for id, c := range raw.Commitments {
		g.commitments[id] = c
	}

	for key, val := range raw.Reinforcements {
		var parts [2]string
		for i, ch := range strings.Split(key, "<->") {
			if i < 2 {
				parts[i] = ch
			}
		}
		g.reinforcements[parts] = val
	}
}

func (g *Graph) save() {
	commitments := make(map[string]*Commitment)
	for id, c := range g.commitments {
		commitments[id] = c
	}

	reinforcements := make(map[string]float64)
	for key, val := range g.reinforcements {
		reinforcements[key[0]+"<->"+key[1]] = val
	}

	data := struct {
		Commitments    map[string]*Commitment `json:"commitments"`
		Reinforcements map[string]float64     `json:"reinforcements"`
	}{
		Commitments:    commitments,
		Reinforcements: reinforcements,
	}

	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}

	os.MkdirAll(filepath.Dir(g.path), 0700)
	os.WriteFile(g.path, raw, 0600)
}
