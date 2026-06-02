package test

import (
	"testing"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
)

func TestNewAdversarialChallenge(t *testing.T) {
	pool := evolution.NewPool(100)
	ac := NewAdversarialChallenge(pool)
	if ac == nil {
		t.Fatal("expected AdversarialChallenge")
	}
}

func TestGenerateChallenges(t *testing.T) {
	pool := evolution.NewPool(100)
	ac := NewAdversarialChallenge(pool)
	challenges := ac.GenerateChallenges()
	if len(challenges) == 0 {
		t.Error("expected at least some challenges")
	}
}

func TestGenerateChallengesHasExtremeInput(t *testing.T) {
	pool := evolution.NewPool(100)
	ac := NewAdversarialChallenge(pool)
	challenges := ac.GenerateChallenges()

	hasExtreme := false
	for _, c := range challenges {
		if c.Description == "very long input (100KB random data)" {
			hasExtreme = true
			break
		}
	}
	if !hasExtreme {
		t.Error("expected extreme input challenge")
	}
}

func TestGenerateChallengesHasEmptyString(t *testing.T) {
	pool := evolution.NewPool(100)
	ac := NewAdversarialChallenge(pool)
	challenges := ac.GenerateChallenges()

	hasEmpty := false
	for _, c := range challenges {
		if c.Description == "empty string input" {
			hasEmpty = true
			break
		}
	}
	if !hasEmpty {
		t.Error("expected empty string challenge")
	}
}

func TestGenerateChallengesAllHandled(t *testing.T) {
	pool := evolution.NewPool(100)
	ac := NewAdversarialChallenge(pool)
	challenges := ac.GenerateChallenges()

	for _, c := range challenges {
		if c.Expected != "handled" {
			t.Errorf("challenge %q has unexpected expected value: %s", c.Description, c.Expected)
		}
	}
}

func TestGenePoolEdgeCases(t *testing.T) {
	pool := evolution.NewPool(10)
	ac := NewAdversarialChallenge(pool)
	challenges := ac.GenePoolEdgeCases()

	t.Logf("Gene pool edge cases: %d", len(challenges))
}

func TestChallengeHasInput(t *testing.T) {
	pool := evolution.NewPool(100)
	ac := NewAdversarialChallenge(pool)
	challenges := ac.GenerateChallenges()

	for _, c := range challenges {
		if c.Input == nil {
			t.Errorf("challenge %q has nil input", c.Description)
		}
	}
}
