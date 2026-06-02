package evolution

import (
	"hash/fnv"
	"math"
	"sync"
)

type LSHash struct {
	mu       sync.RWMutex
	buckets  map[uint64][]*Gene
	numFuncs int
	vectors  []GeneVector
}

type GeneVector []float64

func NewLSH(numFuncs int) *LSHash {
	return &LSHash{
		buckets:  make(map[uint64][]*Gene),
		numFuncs: numFuncs,
		vectors:  make([]GeneVector, 0),
	}
}

func (l *LSHash) Hash(gene *Gene) uint64 {
	h := fnv.New64a()
	h.Write([]byte(gene.Kind))
	h.Write([]byte(gene.Description))

	for key, val := range gene.Alleles {
		h.Write([]byte(key))
		switch v := val.(type) {
		case float64:
			b := make([]byte, 8)
			bits := math.Float64bits(v)
			for i := 0; i < 8; i++ {
				b[i] = byte(bits >> (i * 8))
			}
			h.Write(b)
		case string:
			h.Write([]byte(v))
		}
	}

	return h.Sum64()
}

func (l *LSHash) Insert(gene *Gene) {
	l.mu.Lock()
	defer l.mu.Unlock()

	bucketID := l.Hash(gene)
	l.buckets[bucketID] = append(l.buckets[bucketID], gene)
}

func (l *LSHash) Remove(gene *Gene) {
	l.mu.Lock()
	defer l.mu.Unlock()

	bucketID := l.Hash(gene)
	bucket := l.buckets[bucketID]

	for i, g := range bucket {
		if g.ID == gene.ID {
			l.buckets[bucketID] = append(bucket[:i], bucket[i+1:]...)
			return
		}
	}
}

func (l *LSHash) GetNiche(gene *Gene) []*Gene {
	l.mu.RLock()
	defer l.mu.RUnlock()

	bucketID := l.Hash(gene)
	return l.buckets[bucketID]
}

func (l *LSHash) NicheCounts() map[string]int {
	l.mu.RLock()
	defer l.mu.RUnlock()

	counts := make(map[string]int)
	for _, bucket := range l.buckets {
		niches := make(map[string]bool)
		for _, g := range bucket {
			niches[g.Kind] = true
		}
		for niche := range niches {
			counts[niche]++
		}
	}
	return counts
}

func (l *LSHash) NicheSizes() map[uint64]int {
	l.mu.RLock()
	defer l.mu.RUnlock()

	sizes := make(map[uint64]int)
	for id, bucket := range l.buckets {
		sizes[id] = len(bucket)
	}
	return sizes
}

func (l *LSHash) DiversityScore() float64 {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if len(l.buckets) == 0 {
		return 0
	}

	total := 0
	for _, bucket := range l.buckets {
		total += len(bucket)
	}

	var entropy float64
	for _, bucket := range l.buckets {
		p := float64(len(bucket)) / float64(total)
		if p > 0 {
			entropy -= p * math.Log2(p)
		}
	}

	maxEntropy := math.Log2(float64(len(l.buckets)))
	if maxEntropy == 0 {
		return 0
	}

	return entropy / maxEntropy
}
