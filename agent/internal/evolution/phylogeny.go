package evolution

import "sort"

type Phylogeny struct {
	pool *Pool
}

func NewPhylogeny(pool *Pool) *Phylogeny {
	return &Phylogeny{pool: pool}
}

func (p *Phylogeny) Lineage(id GeneID) []*Gene {
	var chain []*Gene
	gene := p.pool.Get(id)
	if gene == nil {
		return chain
	}

	visited := make(map[GeneID]bool)
	current := gene
	for current != nil && !visited[current.ID] {
		visited[current.ID] = true
		chain = append([]*Gene{current}, chain...)
		if len(current.Lineage) > 0 {
			current = p.pool.Get(current.Lineage[0])
		} else {
			current = nil
		}
	}

	return chain
}

func (p *Phylogeny) Ancestors(id GeneID, depth int) []*Gene {
	gene := p.pool.Get(id)
	if gene == nil || depth <= 0 {
		return nil
	}

	var ancestors []*Gene
	visited := make(map[GeneID]bool)
	current := gene
	for i := 0; i < depth && current != nil; i++ {
		if len(current.Lineage) > 0 {
			parent := p.pool.Get(current.Lineage[0])
			if parent != nil && !visited[parent.ID] {
				visited[parent.ID] = true
				ancestors = append(ancestors, parent)
				current = parent
			} else {
				break
			}
		} else {
			break
		}
	}

	return ancestors
}

func (p *Phylogeny) Descendants(id GeneID) []*Gene {
	var result []*Gene
	all := p.pool.List("")

	for _, g := range all {
		for _, lid := range g.Lineage {
			if lid == id {
				result = append(result, g)
				break
			}
		}
	}

	return result
}

func (p *Phylogeny) MostInfluential(n int) []*Gene {
	all := p.pool.List("")
	if n <= 0 || n > len(all) {
		n = len(all)
	}

	descendantCount := make(map[GeneID]int)
	for _, g := range all {
		for _, lid := range g.Lineage {
			descendantCount[lid]++
		}
	}

	sorted := make([]*Gene, len(all))
	copy(sorted, all)
	sort.Slice(sorted, func(i, j int) bool {
		return descendantCount[sorted[i].ID] > descendantCount[sorted[j].ID]
	})

	if n > len(sorted) {
		n = len(sorted)
	}

	return sorted[:n]
}
