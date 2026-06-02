package memory

import (
	"math"
	"sync"
)

type HNSWIndex struct {
	mu        sync.RWMutex
	vectors   []Vector
	labels    []string
	maxNodes  int
	embedding EmbeddingService
}

type Vector []float64

func NewHNSWIndex(capacity int, embedding EmbeddingService) *HNSWIndex {
	return &HNSWIndex{
		vectors:   make([]Vector, 0, capacity),
		labels:    make([]string, 0, capacity),
		maxNodes:  capacity,
		embedding: embedding,
	}
}

func (idx *HNSWIndex) Insert(rec Record) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if len(idx.vectors) >= idx.maxNodes {
		return
	}

	var vec Vector
	if idx.embedding != nil {
		embedded, err := idx.embedding.Embed(rec.Summary)
		if err == nil {
			vec = embedded
		}
	}

	if vec == nil {
		vec = make(Vector, 8)
		for i := range vec {
			vec[i] = float64(rec.Priority) * math.Sin(float64(i+1)*float64(len(idx.vectors)+1))
		}
	}

	idx.vectors = append(idx.vectors, vec)
	idx.labels = append(idx.labels, rec.Type)
}

func (idx *HNSWIndex) Search(query []float64, k int) []Record {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	if len(idx.vectors) == 0 {
		return nil
	}

	type scored struct {
		index int
		dist  float64
	}

	scores := make([]scored, len(idx.vectors))
	for i, vec := range idx.vectors {
		dist := cosineDistance(query, vec)
		scores[i] = scored{index: i, dist: dist}
	}

	for i := 0; i < len(scores); i++ {
		for j := i + 1; j < len(scores); j++ {
			if scores[j].dist < scores[i].dist {
				scores[i], scores[j] = scores[j], scores[i]
			}
		}
	}

	if k > len(scores) {
		k = len(scores)
	}

	results := make([]Record, 0, k)
	for i := 0; i < k; i++ {
		results = append(results, Record{
			Type:   idx.labels[scores[i].index],
			Source: "hnsw",
		})
	}
	return results
}

func cosineDistance(a, b []float64) float64 {
	if len(a) != len(b) {
		return 1.0
	}

	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 1.0
	}

	return 1.0 - dot/(math.Sqrt(normA)*math.Sqrt(normB))
}

func (idx *HNSWIndex) Len() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.vectors)
}
