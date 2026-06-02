package memory

import (
	"hash/fnv"
	"math"
	"strings"
)

type EmbeddingService interface {
	Embed(text string) ([]float64, error)
	Dimension() int
}

type LocalEmbedding struct {
	dimension int
}

func NewLocalEmbedding(dimension int) *LocalEmbedding {
	return &LocalEmbedding{dimension: dimension}
}

func (e *LocalEmbedding) Embed(text string) ([]float64, error) {
	vec := make([]float64, e.dimension)
	words := strings.Fields(text)
	if len(words) == 0 {
		return vec, nil
	}

	for _, word := range words {
		h := fnv.New64a()
		h.Write([]byte(strings.ToLower(word)))
		hash := h.Sum64()
		for i := range vec {
			bit := (hash >> uint(i%64)) & 1
			if bit == 1 {
				vec[i] += 1.0
			}
		}
	}

	norm := 0.0
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range vec {
			vec[i] /= norm
		}
	}

	return vec, nil
}

func (e *LocalEmbedding) Dimension() int {
	return e.dimension
}
