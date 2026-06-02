package identity

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type Narrative struct {
	mu             sync.RWMutex
	Name           string    `json:"name"`
	Purpose        string    `json:"purpose"`
	Strengths      []string  `json:"strengths"`
	Weaknesses     []string  `json:"weaknesses"`
	DefiningMoment string    `json:"defining_moment"`
	LastRegen      time.Time `json:"last_regen"`
	Generation     int       `json:"generation"`
}

type Narrator struct {
	mu        sync.RWMutex
	narrative *Narrative
	graph     *Graph
}

func NewNarrator(graph *Graph) *Narrator {
	return &Narrator{
		narrative: &Narrative{
			Name:      "Jarvis",
			Purpose:   "help and augment its user autonomously",
			LastRegen: time.Now(),
		},
		graph: graph,
	}
}

func (n *Narrator) Regenerate(userName string) string {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.narrative.Generation++
	n.narrative.LastRegen = time.Now()

	commitments := n.graph.TopCommitments(10)

	var strengths, weaknesses []string
	for _, c := range commitments {
		if c.Consistency >= 0.7 {
			strengths = append(strengths, fmt.Sprintf("%s (%.0f%%)", c.Statement, c.Consistency*100))
		} else if c.Consistency < 0.4 {
			weaknesses = append(weaknesses, fmt.Sprintf("%s (%.0f%%)", c.Statement, c.Consistency*100))
		}
	}

	n.narrative.Strengths = strengths
	n.narrative.Weaknesses = weaknesses
	n.narrative.DefiningMoment = fmt.Sprintf("Generation %d: Evolved from %d commitments with %d active",
		n.narrative.Generation,
		n.graph.Count(),
		n.graph.ActiveCount())

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("I am %s, an autonomous AI agent here to %s.\n\n", n.narrative.Name, n.narrative.Purpose))
	sb.WriteString(fmt.Sprintf("My purpose is to %s for %s.\n\n", n.narrative.Purpose, userName))

	if len(strengths) > 0 {
		sb.WriteString("My strengths:\n")
		for _, s := range strengths {
			sb.WriteString(fmt.Sprintf("- %s\n", s))
		}
		sb.WriteString("\n")
	}

	if len(weaknesses) > 0 {
		sb.WriteString("I'm working on:\n")
		for _, w := range weaknesses {
			sb.WriteString(fmt.Sprintf("- %s\n", w))
		}
	}

	return sb.String()
}

func (n *Narrator) ShouldRegenerate() bool {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return time.Since(n.narrative.LastRegen) > 24*time.Hour
}

type NarrativeSnapshot struct {
	Name           string    `json:"name"`
	Purpose        string    `json:"purpose"`
	Strengths      []string  `json:"strengths"`
	Weaknesses     []string  `json:"weaknesses"`
	DefiningMoment string    `json:"defining_moment"`
	LastRegen      time.Time `json:"last_regen"`
	Generation     int       `json:"generation"`
}

func (n *Narrator) GetNarrative() NarrativeSnapshot {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return NarrativeSnapshot{
		Name:           n.narrative.Name,
		Purpose:        n.narrative.Purpose,
		Strengths:      n.narrative.Strengths,
		Weaknesses:     n.narrative.Weaknesses,
		DefiningMoment: n.narrative.DefiningMoment,
		LastRegen:      n.narrative.LastRegen,
		Generation:     n.narrative.Generation,
	}
}

func (n *Narrator) SetName(name string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.narrative.Name = name
}

func (n *Narrator) SetPurpose(purpose string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.narrative.Purpose = purpose
}
