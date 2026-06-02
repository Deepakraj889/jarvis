package cognition

import (
	"strings"
	"sync"
	"time"
)

type TraceMine struct {
	mu                     sync.Mutex
	alternativesConsidered []string
	abandonedPaths         []string
	certaintySignals       []CertaintySignal
	knowledgeGaps          []string
	mindChanges            []MindChange
	blindSpots             []string
}

type CertaintySignal struct {
	Statement string  `json:"statement"`
	Level     float64 `json:"level"`
}

type MindChange struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Reason string `json:"reason"`
}

func NewTraceMine() *TraceMine {
	return &TraceMine{}
}

func (tm *TraceMine) Mine(thinkingOutput string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tm.alternativesConsidered = extractAlternatives(thinkingOutput)
	tm.abandonedPaths = extractAbandonedPaths(thinkingOutput)
	tm.certaintySignals = extractCertaintySignals(thinkingOutput)
	tm.knowledgeGaps = extractKnowledgeGaps(thinkingOutput)
	tm.mindChanges = extractMindChanges(thinkingOutput)
	tm.blindSpots = extractBlindSpots(thinkingOutput)
}

func (tm *TraceMine) GetAlternatives() []string {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.alternativesConsidered
}

func (tm *TraceMine) GetAbandonedPaths() []string {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.abandonedPaths
}

func (tm *TraceMine) GetCertaintySignals() []CertaintySignal {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.certaintySignals
}

func (tm *TraceMine) GetKnowledgeGaps() []string {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.knowledgeGaps
}

func (tm *TraceMine) GetMindChanges() []MindChange {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.mindChanges
}

func extractAlternatives(text string) []string {
	var alternatives []string
	markers := []string{"alternatively", "another approach", "other option", "could also", "maybe consider"}

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		lower := strings.ToLower(line)
		for _, marker := range markers {
			if strings.Contains(lower, marker) {
				alternatives = append(alternatives, strings.TrimSpace(line))
				break
			}
		}
	}

	if len(alternatives) > 10 {
		alternatives = alternatives[:10]
	}
	return alternatives
}

func extractAbandonedPaths(text string) []string {
	var paths []string
	markers := []string{"but that won't work", "disregard that", "scrap that", "not viable", "too complex"}

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		lower := strings.ToLower(line)
		for _, marker := range markers {
			if strings.Contains(lower, marker) {
				paths = append(paths, strings.TrimSpace(line))
				break
			}
		}
	}
	return paths
}

func extractCertaintySignals(text string) []CertaintySignal {
	var signals []CertaintySignal
	highCertainty := []string{"definitely", "certainly", "without doubt", "clearly", "obviously"}
	lowCertainty := []string{"maybe", "perhaps", "possibly", "unclear", "uncertain", "not sure"}

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		lower := strings.ToLower(line)
		for _, marker := range highCertainty {
			if strings.Contains(lower, marker) {
				signals = append(signals, CertaintySignal{Statement: line, Level: 0.9})
				break
			}
		}
		for _, marker := range lowCertainty {
			if strings.Contains(lower, marker) {
				signals = append(signals, CertaintySignal{Statement: line, Level: 0.3})
				break
			}
		}
	}
	return signals
}

func extractKnowledgeGaps(text string) []string {
	var gaps []string
	markers := []string{"i don't know", "i'm not sure", "need more info", "insufficient data", "knowledge gap", "don't have"}

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		lower := strings.ToLower(line)
		for _, marker := range markers {
			if strings.Contains(lower, marker) {
				gaps = append(gaps, strings.TrimSpace(line))
				break
			}
		}
	}
	return gaps
}

func extractMindChanges(text string) []MindChange {
	var changes []MindChange
	markers := []string{"on second thought", "actually", "wait", "correction", "revised", "updated my thinking"}

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		lower := strings.ToLower(line)
		for _, marker := range markers {
			if strings.Contains(lower, marker) {
				changes = append(changes, MindChange{From: "previous", To: "revised", Reason: line})
				break
			}
		}
	}
	return changes
}

func extractBlindSpots(text string) []string {
	return extractKnowledgeGaps(text)
}

func (tm *TraceMine) LastUpdated() time.Time {
	return time.Now()
}
