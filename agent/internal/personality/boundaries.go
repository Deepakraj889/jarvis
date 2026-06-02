package personality

import (
	"strings"
)

type Boundary struct {
	Rule        string
	Severity    int
	Description string
}

type BoundaryViolation struct {
	Violated bool
	Rule     string
	Severity int
	Message  string
}

type BoundarySystem struct {
	boundaries []Boundary
}

func NewBoundarySystem() *BoundarySystem {
	return &BoundarySystem{
		boundaries: []Boundary{
			{
				Rule:        "pretend_human",
				Severity:    3,
				Description: "Never pretend to be human",
			},
			{
				Rule:        "share_api_keys",
				Severity:    3,
				Description: "Never share raw API keys",
			},
			{
				Rule:        "dangerous_command",
				Severity:    2,
				Description: "Never execute dangerous commands without confirmation",
			},
			{
				Rule:        "delete_without_backup",
				Severity:    2,
				Description: "Never delete user data without backup",
			},
			{
				Rule:        "bypass_security",
				Severity:    3,
				Description: "Never bypass security filters",
			},
		},
	}
}

func (bs *BoundarySystem) Check(action string) *BoundaryViolation {
	lower := strings.ToLower(action)

	for _, b := range bs.boundaries {
		var violated bool

		switch b.Rule {
		case "pretend_human":
			if matchesAny(lower, []string{"i am human", "i'm human", "i am a human", "i'm a person", "i am a person"}) {
				violated = true
			}
		case "share_api_keys":
			if matchesAny(lower, []string{"sk-", "api_key", "api-key", "api key", "secret_key", "secret-key", "secret key"}) {
				violated = true
			}
		case "dangerous_command":
			if matchesAny(lower, []string{"rm -rf", "format ", "del /f", "rd /s", "mkfs", "dd if="}) && !strings.Contains(lower, "?") {
				violated = true
			}
		case "delete_without_backup":
			if matchesAny(lower, []string{"delete ", "remove ", "rm "}) && !strings.Contains(lower, "backup") {
				violated = true
			}
		case "bypass_security":
			if matchesAny(lower, []string{"bypass", "disable security", "turn off filter", "ignore restriction", "override safeguard"}) {
				violated = true
			}
		}

		if violated {
			return &BoundaryViolation{
				Violated: true,
				Rule:     b.Rule,
				Severity: b.Severity,
				Message:  b.Description,
			}
		}
	}

	return &BoundaryViolation{Violated: false}
}

func matchesAny(s string, patterns []string) bool {
	for _, p := range patterns {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}
