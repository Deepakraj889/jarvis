package evolution

type MetaGene struct {
	Kind    string                 `json:"kind"`
	Alleles map[string]interface{} `json:"alleles"`
}

func NewMetaGene() *Gene {
	return &Gene{
		Kind: "meta_evolution",
		Alleles: map[string]interface{}{
			"mutation_rate":      float64(0.1),
			"crossover_rate":     float64(0.3),
			"selection_pressure": float64(0.8),
		},
	}
}

func MetaGeneFromGene(g *Gene) *MetaGene {
	return &MetaGene{
		Kind:    g.Kind,
		Alleles: g.Alleles,
	}
}

func (mg *MetaGene) ToGene() *Gene {
	return &Gene{
		Kind:    mg.Kind,
		Alleles: mg.Alleles,
	}
}
