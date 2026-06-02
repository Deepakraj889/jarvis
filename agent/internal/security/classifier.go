package security

import "regexp"

type ClassificationLevel int

const (
	LevelPublic       ClassificationLevel = 0
	LevelInternal     ClassificationLevel = 1
	LevelConfidential ClassificationLevel = 2
	LevelCritical     ClassificationLevel = 3
)

func (l ClassificationLevel) String() string {
	switch l {
	case LevelPublic:
		return "public"
	case LevelInternal:
		return "internal"
	case LevelConfidential:
		return "confidential"
	case LevelCritical:
		return "critical"
	default:
		return "unknown"
	}
}

type ClassificationResult struct {
	Level    ClassificationLevel `json:"level"`
	Label    string              `json:"label"`
	Matches  []string            `json:"matches,omitempty"`
	Redacted string              `json:"redacted,omitempty"`
}

var patterns = []struct {
	label   string
	level   ClassificationLevel
	pattern *regexp.Regexp
}{
	{
		label:   "credit_card",
		level:   LevelCritical,
		pattern: regexp.MustCompile(`\b(?:\d{4}[-\s]?){3}\d{4}\b`),
	},
	{
		label:   "ssn",
		level:   LevelCritical,
		pattern: regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`),
	},
	{
		label:   "bank_account",
		level:   LevelCritical,
		pattern: regexp.MustCompile(`\b\d{12,17}\b`),
	},
	{
		label:   "email",
		level:   LevelInternal,
		pattern: regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`),
	},
	{
		label:   "phone_us",
		level:   LevelConfidential,
		pattern: regexp.MustCompile(`\b\d{3}[-.]?\d{3}[-.]?\d{4}\b`),
	},
	{
		label:   "api_key",
		level:   LevelCritical,
		pattern: regexp.MustCompile(`\b(sk-[A-Za-z0-9]{20,}|api[-_]?key[-_]?[=:]["']?[A-Za-z0-9]{16,}|token[:=]["']?[A-Za-z0-9]{16,})\b`),
	},
	{
		label:   "keyword_confidential",
		level:   LevelConfidential,
		pattern: regexp.MustCompile(`(?i)\b(confidential|secret|private|classified|proprietary|internal only)\b`),
	},
}

type Classifier struct{}

func NewClassifier() *Classifier {
	return &Classifier{}
}

func (c *Classifier) Classify(text string) ClassificationResult {
	highest := LevelPublic
	var allMatches []string

	for _, p := range patterns {
		matches := p.pattern.FindAllString(text, -1)
		if len(matches) > 0 {
			allMatches = append(allMatches, matches...)
			if p.level > highest {
				highest = p.level
			}
		}
	}

	result := ClassificationResult{
		Level:   highest,
		Label:   highest.String(),
		Matches: allMatches,
	}

	if highest >= LevelConfidential {
		result.Redacted = c.Redact(text)
	} else {
		result.Redacted = text
	}

	return result
}

func (c *Classifier) ContainsCritical(text string) bool {
	return c.Classify(text).Level >= LevelCritical
}

func (c *Classifier) ContainsConfidential(text string) bool {
	return c.Classify(text).Level >= LevelConfidential
}

func (c *Classifier) Redact(text string) string {
	redacted := text
	for _, p := range patterns {
		if p.level >= LevelConfidential {
			redacted = p.pattern.ReplaceAllString(redacted, "[REDACTED]")
		}
	}
	return redacted
}
