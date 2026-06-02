package evolution

import (
	"time"
)

func (p *Pool) HibernateUnused(threshold time.Duration) int {
	p.mu.Lock()
	defer p.mu.Unlock()

	count := 0
	now := time.Now()
	for _, g := range p.genes {
		if g.Status == "active" && now.Sub(g.LastUsed) > threshold {
			g.Status = "hibernating"
			g.Alive = false
			count++
		}
	}
	return count
}

func (p *Pool) PurgeArchived(threshold time.Duration) int {
	p.mu.Lock()
	defer p.mu.Unlock()

	count := 0
	now := time.Now()
	var kept []*Gene
	for _, g := range p.genes {
		if g.Status == "hibernating" && now.Sub(g.LastUsed) > threshold {
			g.Status = "archived"
			g.Alive = false
			count++
			continue
		}
		kept = append(kept, g)
	}
	p.genes = kept
	return count
}

func (p *Pool) HibernatingCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	count := 0
	for _, g := range p.genes {
		if g.Status == "hibernating" {
			count++
		}
	}
	return count
}
