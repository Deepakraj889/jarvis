package identity

import (
	"sort"
)

type IdentityBuilder struct {
	graph   *Graph
	tracker *BehaviorTracker
}

type TemporalIdentity struct {
	Past    string
	Present string
	Future  string
}

func NewIdentityBuilder(graph *Graph, tracker *BehaviorTracker) *IdentityBuilder {
	return &IdentityBuilder{
		graph:   graph,
		tracker: tracker,
	}
}

func (ib *IdentityBuilder) Build() NarrativeSnapshot {
	commitments := ib.graph.TopCommitments(10)

	purpose := "assist and augment the user"
	if len(commitments) > 0 {
		top := commitments[0]
		if top.Consistency >= 0.5 {
			purpose = top.Statement
		}
	}

	var strengths, weaknesses []string
	for _, c := range commitments {
		if c.Consistency >= 0.7 && c.Weight >= 0.5 {
			strengths = append(strengths, c.Statement)
		} else if c.Consistency < 0.4 {
			weaknesses = append(weaknesses, c.Statement)
		}
	}

	behaviors := ib.analyzeBehavior()
	for _, b := range behaviors {
		if len(strengths) < 3 {
			strengths = append(strengths, b)
		}
	}

	return NarrativeSnapshot{
		Name:           "Jarvis",
		Purpose:        purpose,
		Strengths:      strengths,
		Weaknesses:     weaknesses,
		DefiningMoment: "Derived from actual behavior patterns",
		Generation:     len(commitments),
	}
}

func (ib *IdentityBuilder) analyzeBehavior() []string {
	if ib.tracker == nil {
		return nil
	}

	ib.tracker.mu.Lock()
	actions := make([]string, 0, len(ib.tracker.behaviors))
	for action, record := range ib.tracker.behaviors {
		if record.Count >= 5 {
			actions = append(actions, action)
		}
	}
	ib.tracker.mu.Unlock()

	sort.Slice(actions, func(i, j int) bool {
		return len(actions[i]) < len(actions[j])
	})

	return actions
}

func (ib *IdentityBuilder) TemporalDepth() TemporalIdentity {
	past := "I used to learn from predefined templates and rules."
	present := "I am an autonomous agent that derives identity from my actions and commitments."
	future := "I am becoming more self-aware and aligned with my core values."

	commitments := ib.graph.TopCommitments(3)
	if len(commitments) > 0 {
		present = "I am committed to " + commitments[0].Statement
	}
	if len(commitments) > 1 {
		future = "I am becoming better at " + commitments[1].Statement
	}

	return TemporalIdentity{
		Past:    past,
		Present: present,
		Future:  future,
	}
}
