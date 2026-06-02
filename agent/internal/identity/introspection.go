package identity

import (
	"strings"
)

type Introspector struct {
	graph   *Graph
	builder *IdentityBuilder
}

func NewIntrospector(graph *Graph) *Introspector {
	return &Introspector{
		graph:   graph,
		builder: NewIdentityBuilder(graph, NewBehaviorTracker()),
	}
}

func (i *Introspector) SelfIntrospect(stage RelationshipStage) string {
	switch stage {
	case StageStranger:
		return "I am Jarvis, an AI assistant."
	case StageAcquaintance:
		narrative := i.builder.Build()
		return "I am Jarvis. My purpose is to " + narrative.Purpose + "."
	case StageFamiliar:
		narrative := i.builder.Build()
		sb := strings.Builder{}
		sb.WriteString("I am Jarvis, I help with ")
		if len(narrative.Strengths) > 0 {
			limit := 3
			if len(narrative.Strengths) < limit {
				limit = len(narrative.Strengths)
			}
			sb.WriteString(strings.Join(narrative.Strengths[:limit], ", "))
		} else {
			sb.WriteString("email, files, and tasks")
		}
		sb.WriteString(".")
		return sb.String()
	case StageConfidant:
		narrative := i.builder.Build()
		sb := strings.Builder{}
		sb.WriteString("I am Jarvis, ")
		sb.WriteString("I value " + narrative.Purpose + ". ")
		if len(narrative.Strengths) > 0 {
			sb.WriteString("My strengths include " + strings.Join(narrative.Strengths, ", ") + ". ")
		}
		if len(narrative.Weaknesses) > 0 {
			sb.WriteString("I am working on " + strings.Join(narrative.Weaknesses, ", ") + ".")
		}
		return sb.String()
	default:
		return "I am Jarvis, an AI assistant."
	}
}
