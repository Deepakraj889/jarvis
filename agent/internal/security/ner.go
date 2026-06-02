package security

import (
	"regexp"
	"strings"
)

type NERPattern struct {
	EntityType   string
	Patterns     []*regexp.Regexp
	ContextWords []string
	Confidence   float64
}

type NERResult struct {
	EntityType string  `json:"entity_type"`
	Value      string  `json:"value"`
	Start      int     `json:"start"`
	End        int     `json:"end"`
	Confidence float64 `json:"confidence"`
}

type NERDetector struct {
	patterns []NERPattern
}

func NewNERDetector() *NERDetector {
	return &NERDetector{
		patterns: []NERPattern{
			{
				EntityType:   "credit_card",
				Patterns:     []*regexp.Regexp{regexp.MustCompile(`\b(?:\d{4}[-\s]?){3}\d{4}\b`)},
				ContextWords: []string{"card", "credit", "cc", "visa", "mastercard", "amex", "debit", "payment"},
				Confidence:   0.85,
			},
			{
				EntityType:   "ssn",
				Patterns:     []*regexp.Regexp{regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)},
				ContextWords: []string{"ssn", "social", "security", "tax", "tin"},
				Confidence:   0.9,
			},
			{
				EntityType:   "email",
				Patterns:     []*regexp.Regexp{regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)},
				ContextWords: []string{"email", "mail", "@"},
				Confidence:   0.7,
			},
			{
				EntityType:   "phone",
				Patterns:     []*regexp.Regexp{regexp.MustCompile(`\b\d{3}[-.]?\d{3}[-.]?\d{4}\b`)},
				ContextWords: []string{"phone", "call", "mobile", "tel", "cell", "number"},
				Confidence:   0.65,
			},
			{
				EntityType:   "api_key",
				Patterns:     []*regexp.Regexp{regexp.MustCompile(`\b(sk-[A-Za-z0-9]{20,}|api[-_]?key[-_]?[=:]["']?[A-Za-z0-9]{16,}|token[:=]["']?[A-Za-z0-9]{16,})\b`)},
				ContextWords: []string{"api", "key", "token", "secret", "auth"},
				Confidence:   0.9,
			},
			{
				EntityType:   "address",
				Patterns:     []*regexp.Regexp{regexp.MustCompile(`\b\d{1,5}\s+[A-Za-z0-9\s,]+(?:street|st|avenue|ave|road|rd|drive|dr|lane|ln|blvd|boulevard)\b`)},
				ContextWords: []string{"address", "addr", "mailing", "shipping", "billing", "residence"},
				Confidence:   0.6,
			},
			{
				EntityType:   "name",
				Patterns:     []*regexp.Regexp{regexp.MustCompile(`\b(?:Mr\.|Mrs\.|Ms\.|Dr\.|Prof\.)\s+[A-Z][a-z]+\b`)},
				ContextWords: []string{"name", "called", "named", "known as", "introduce"},
				Confidence:   0.6,
			},
		},
	}
}

func (d *NERDetector) Detect(text string) []NERResult {
	var results []NERResult
	lower := strings.ToLower(text)

	for _, pat := range d.patterns {
		for _, re := range pat.Patterns {
			matches := re.FindAllStringIndex(text, -1)
			for _, m := range matches {
				confidence := pat.Confidence
				start := m[0]
				end := m[1]

				ctxStart := start - 60
				if ctxStart < 0 {
					ctxStart = 0
				}
				ctxEnd := end + 60
				if ctxEnd > len(lower) {
					ctxEnd = len(lower)
				}
				context := lower[ctxStart:ctxEnd]

				for _, cw := range pat.ContextWords {
					if strings.Contains(context, cw) {
						confidence += 0.1
					}
				}

				if confidence > 1.0 {
					confidence = 1.0
				}

				if confidence > 0.6 {
					results = append(results, NERResult{
						EntityType: pat.EntityType,
						Value:      text[start:end],
						Start:      start,
						End:        end,
						Confidence: confidence,
					})
				}
			}
		}
	}
	return results
}

func (d *NERDetector) Classify(text string) (ClassificationLevel, []NERResult) {
	results := d.Detect(text)
	highest := LevelPublic

	for _, r := range results {
		level := d.entityLevel(r.EntityType, r.Confidence)
		if level > highest {
			highest = level
		}
	}

	return highest, results
}

func (d *NERDetector) entityLevel(entityType string, confidence float64) ClassificationLevel {
	if confidence > 0.85 {
		switch entityType {
		case "credit_card", "ssn", "api_key":
			return LevelCritical
		case "email", "address", "phone":
			return LevelConfidential
		case "name":
			return LevelInternal
		}
	}
	if confidence > 0.7 {
		switch entityType {
		case "credit_card", "ssn", "api_key":
			return LevelCritical
		case "email", "phone", "address":
			return LevelConfidential
		case "name":
			return LevelInternal
		}
	}
	switch entityType {
	case "credit_card", "ssn", "api_key":
		return LevelConfidential
	case "email", "phone", "address":
		return LevelInternal
	case "name":
		return LevelInternal
	}
	return LevelPublic
}
