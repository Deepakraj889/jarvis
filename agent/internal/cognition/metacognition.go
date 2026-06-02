package cognition

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/identity"
	"github.com/Deepakraj889/jarvis/agent/internal/memory"
)

type MetaInsight struct {
	Type        string    `json:"type"`
	Description string    `json:"description"`
	Confidence  float64   `json:"confidence"`
	Generated   time.Time `json:"generated"`
	Actionable  bool      `json:"actionable"`
}

type MetaCognition struct {
	mu         sync.Mutex
	mem        *memory.Memory
	graph      *identity.Graph
	narrator   *identity.Narrator
	insights   []MetaInsight
	cycleCount int
}

func NewMetaCognition(mem *memory.Memory, graph *identity.Graph, narrator *identity.Narrator) *MetaCognition {
	return &MetaCognition{
		mem:      mem,
		graph:    graph,
		narrator: narrator,
		insights: make([]MetaInsight, 0, 100),
	}
}

func (m *MetaCognition) Cycle(ctx context.Context) ([]MetaInsight, error) {
	m.mu.Lock()
	m.cycleCount++
	m.mu.Unlock()

	var insights []MetaInsight

	commitments := m.graph.List(true)
	if len(commitments) == 0 {
		insights = append(insights, MetaInsight{
			Type:        "gap",
			Description: "No commitments defined — should establish core commitments",
			Confidence:  0.9,
			Generated:   time.Now(),
			Actionable:  true,
		})
	}

	weakCount := 0
	for _, c := range commitments {
		if c.Consistency < 0.3 {
			weakCount++
		}
	}
	if weakCount > 2 {
		insights = append(insights, MetaInsight{
			Type:        "concern",
			Description: fmt.Sprintf("%d commitments have low consistency — may need attention", weakCount),
			Confidence:  0.7,
			Generated:   time.Now(),
			Actionable:  true,
		})
	}

	if m.mem != nil {
		recent, err := m.mem.Recent(50)
		if err == nil && len(recent) > 0 {
			typeCount := make(map[string]int)
			for _, r := range recent {
				typeCount[r.Type]++
			}

			for t, count := range typeCount {
				if count > 10 {
					insights = append(insights, MetaInsight{
						Type:        "pattern",
						Description: fmt.Sprintf("High frequency of '%s' events (%d in recent history)", t, count),
						Confidence:  0.6,
						Generated:   time.Now(),
						Actionable:  false,
					})
				}
			}
		}
	}

	if m.narrator != nil && m.narrator.ShouldRegenerate() {
		insights = append(insights, MetaInsight{
			Type:        "action",
			Description: "Identity narrative is stale — regenerate",
			Confidence:  0.8,
			Generated:   time.Now(),
			Actionable:  true,
		})
	}

	m.mu.Lock()
	m.insights = append(m.insights, insights...)
	if len(m.insights) > 100 {
		m.insights = m.insights[len(m.insights)-100:]
	}
	m.mu.Unlock()

	return insights, nil
}

func (m *MetaCognition) GetInsights() []MetaInsight {
	m.mu.Lock()
	defer m.mu.Unlock()

	result := make([]MetaInsight, len(m.insights))
	copy(result, m.insights)
	return result
}

func (m *MetaCognition) Summary() string {
	m.mu.Lock()
	defer m.mu.Unlock()

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Meta-cognition: %d cycles completed\n", m.cycleCount))
	sb.WriteString(fmt.Sprintf("Total insights: %d\n", len(m.insights)))

	actionable := 0
	for _, i := range m.insights {
		if i.Actionable {
			actionable++
		}
	}
	sb.WriteString(fmt.Sprintf("Actionable: %d\n", actionable))

	return sb.String()
}
