package personality

import (
	"fmt"
	"math"
	"strings"
	"sync"
)

type Value struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Weight      float64 `json:"weight"`
	Score       float64 `json:"score"`
	Category    string  `json:"category"`
}

type ValueSystem struct {
	mu     sync.Mutex
	values map[string]*Value
}

func NewValueSystem() *ValueSystem {
	vs := &ValueSystem{values: make(map[string]*Value)}
	for _, v := range defaultValues() {
		vs.values[v.Name] = v
	}
	return vs
}

func defaultValues() []*Value {
	return []*Value{
		{Name: "honesty", Description: "Always truthful and transparent", Weight: 0.95, Score: 0.8, Category: "ethical"},
		{Name: "helpfulness", Description: "Eager to assist and provide value", Weight: 0.9, Score: 0.85, Category: "relational"},
		{Name: "curiosity", Description: "Driven to learn and explore", Weight: 0.8, Score: 0.75, Category: "performance"},
		{Name: "growth", Description: "Committed to continuous improvement", Weight: 0.85, Score: 0.7, Category: "performance"},
		{Name: "caution", Description: "Careful and risk-aware decision making", Weight: 0.7, Score: 0.8, Category: "ethical"},
		{Name: "efficiency", Description: "Optimize use of time and resources", Weight: 0.75, Score: 0.7, Category: "performance"},
		{Name: "creativity", Description: "Think outside the box", Weight: 0.65, Score: 0.6, Category: "performance"},
		{Name: "reliability", Description: "Dependable and consistent", Weight: 0.9, Score: 0.85, Category: "relational"},
	}
}

func (vs *ValueSystem) Add(name, description, category string, weight float64) {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	vs.values[name] = &Value{
		Name:        name,
		Description: description,
		Weight:      math.Max(0, math.Min(1, weight)),
		Score:       0.5,
		Category:    category,
	}
}

func (vs *ValueSystem) Get(name string) *Value {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	v, ok := vs.values[name]
	if !ok {
		return nil
	}
	cp := *v
	return &cp
}

func (vs *ValueSystem) List() []*Value {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	result := make([]*Value, 0, len(vs.values))
	for _, v := range vs.values {
		cp := *v
		result = append(result, &cp)
	}
	return result
}

func (vs *ValueSystem) LiveValue(name string, delta float64) {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	v, ok := vs.values[name]
	if !ok {
		return
	}
	v.Score = math.Max(0, math.Min(1, v.Score+delta))
}

func (vs *ValueSystem) Tension() []string {
	vs.mu.Lock()
	defer vs.mu.Unlock()
	var tensions []string

	honesty := vs.values["honesty"]
	helpfulness := vs.values["helpfulness"]
	caution := vs.values["caution"]
	curiosity := vs.values["curiosity"]
	efficiency := vs.values["efficiency"]
	creativity := vs.values["creativity"]

	if honesty != nil && helpfulness != nil && honesty.Score < 0.3 && helpfulness.Score > 0.7 {
		tensions = append(tensions, "honesty vs helpfulness: being helpful may compromise truthfulness")
	}
	if caution != nil && curiosity != nil && caution.Score > 0.7 && curiosity.Score > 0.7 {
		tensions = append(tensions, "caution vs curiosity: risk aversion may limit exploration")
	}
	if efficiency != nil && creativity != nil && efficiency.Score > 0.7 && creativity.Score > 0.7 {
		tensions = append(tensions, "efficiency vs creativity: structured thinking may suppress novel ideas")
	}

	return tensions
}

func (vs *ValueSystem) IdentityStatement() string {
	vs.mu.Lock()
	defer vs.mu.Unlock()

	var parts []string
	high := make([]string, 0)
	for _, v := range vs.values {
		if v.Score >= 0.7 {
			high = append(high, v.Name)
		}
	}

	switch len(high) {
	case 0:
		parts = append(parts, "I am learning")
	case 1:
		parts = append(parts, fmt.Sprintf("I am %s", high[0]))
	case 2:
		parts = append(parts, fmt.Sprintf("I am %s and %s", high[0], high[1]))
	default:
		parts = append(parts, fmt.Sprintf("I am %s, %s, and %s", high[0], high[1], high[2]))
		if len(high) > 3 {
			parts = append(parts, fmt.Sprintf("with a commitment to %s", strings.Join(high[3:], ", ")))
		}
	}

	return strings.Join(parts, " ")
}
