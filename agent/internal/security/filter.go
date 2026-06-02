package security

import (
	"strings"
)

type FilterAction int

const (
	ActionPass   FilterAction = 0
	ActionRedact FilterAction = 1
	ActionBlock  FilterAction = 2
)

type FilterResult struct {
	Action     FilterAction `json:"action"`
	Text       string       `json:"text"`
	Reason     string       `json:"reason,omitempty"`
	Matches    []string     `json:"matches,omitempty"`
	Overridden bool         `json:"overridden,omitempty"`
}

type Filter struct {
	classifier *Classifier
	ner        *NERDetector
}

func NewFilter() *Filter {
	return &Filter{
		classifier: NewClassifier(),
		ner:        NewNERDetector(),
	}
}

func (f *Filter) Process(text string) FilterResult {
	nerLevel, nerResults := f.ner.Classify(text)
	classification := f.classifier.Classify(text)

	if nerLevel > classification.Level {
		classification.Level = nerLevel
		classification.Matches = make([]string, len(nerResults))
		for i, r := range nerResults {
			classification.Matches[i] = r.Value
		}
		if nerLevel >= LevelConfidential {
			classification.Redacted = f.classifier.Redact(text)
		} else {
			classification.Redacted = text
		}
	}

	switch classification.Level {
	case LevelCritical:
		return FilterResult{
			Action:  ActionBlock,
			Text:    text,
			Reason:  "critical data detected (credit card, SSN, bank account, API key)",
			Matches: classification.Matches,
		}
	case LevelConfidential:
		return FilterResult{
			Action:  ActionRedact,
			Text:    classification.Redacted,
			Reason:  "confidential data redacted",
			Matches: classification.Matches,
		}
	default:
		return FilterResult{
			Action: ActionPass,
			Text:   text,
		}
	}
}

func (f *Filter) Override(text string) FilterResult {
	classification := f.classifier.Classify(text)

	return FilterResult{
		Action:     ActionPass,
		Text:       text,
		Reason:     "user override",
		Matches:    classification.Matches,
		Overridden: true,
	}
}

func (f *Filter) StripMetadata(text string) string {
	lines := strings.Split(text, "\n")
	var cleaned []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "From:") ||
			strings.HasPrefix(trimmed, "To:") ||
			strings.HasPrefix(trimmed, "CC:") ||
			strings.HasPrefix(trimmed, "BCC:") ||
			strings.HasPrefix(trimmed, "Reply-To:") ||
			strings.HasPrefix(trimmed, "Return-Path:") ||
			strings.HasPrefix(trimmed, "Received:") ||
			strings.HasPrefix(trimmed, "Message-ID:") ||
			strings.HasPrefix(trimmed, "DKIM-Signature:") ||
			strings.HasPrefix(trimmed, "Authentication-Results:") {
			continue
		}
		cleaned = append(cleaned, line)
	}
	return strings.Join(cleaned, "\n")
}
