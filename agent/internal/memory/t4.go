package memory

import (
	"fmt"
	"math"
	"sort"
	"sync"
)

type SemanticGraph struct {
	mu        sync.RWMutex
	embedding EmbeddingService
	vectors   []Vector
	records   []Record
	capacity  int
}

func NewSemanticGraph(embedding EmbeddingService, capacity int) *SemanticGraph {
	return &SemanticGraph{
		embedding: embedding,
		vectors:   make([]Vector, 0, capacity),
		records:   make([]Record, 0, capacity),
		capacity:  capacity,
	}
}

func (g *SemanticGraph) Insert(rec Record) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	vec, err := g.embedding.Embed(rec.Summary)
	if err != nil {
		return fmt.Errorf("embed record: %w", err)
	}

	if len(g.vectors) >= g.capacity {
		g.vectors = g.vectors[1:]
		g.records = g.records[1:]
	}

	g.vectors = append(g.vectors, vec)
	g.records = append(g.records, rec)
	return nil
}

func (g *SemanticGraph) SearchSimilar(text string, k int) ([]Record, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if len(g.vectors) == 0 {
		return nil, nil
	}

	queryVec, err := g.embedding.Embed(text)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	type scored struct {
		rec  Record
		dist float64
	}

	scores := make([]scored, len(g.vectors))
	for i, vec := range g.vectors {
		dist := cosineDistance(queryVec, vec)
		scores[i] = scored{rec: g.records[i], dist: dist}
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].dist < scores[j].dist
	})

	if k > len(scores) {
		k = len(scores)
	}

	results := make([]Record, 0, k)
	for i := 0; i < k; i++ {
		if !math.IsInf(scores[i].dist, 0) {
			results = append(results, scores[i].rec)
		}
	}

	return results, nil
}

func (g *SemanticGraph) Len() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.vectors)
}
