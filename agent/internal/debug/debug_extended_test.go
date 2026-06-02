package debug

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/cognition"
)

func TestNewAuditor(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_auditor")
	defer os.RemoveAll(path)

	aud := NewAuditor(path, time.Minute)
	if aud == nil {
		t.Fatal("expected auditor")
	}
}

func TestAuditorStartStop(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_auditor2")
	defer os.RemoveAll(path)

	aud := NewAuditor(path, 100*time.Millisecond)
	aud.Start()
	time.Sleep(50 * time.Millisecond)
	aud.Stop()

	t.Log("Auditor started and stopped")
}

func TestAdaptiveBudget(t *testing.T) {
	budget := cognition.AdaptiveBudget("short context", 0, 0.5, 1024)
	if budget <= 0 {
		t.Errorf("expected positive budget, got %d", budget)
	}
	if budget > 32000 {
		t.Errorf("expected budget <= 32000, got %d", budget)
	}
	t.Logf("Budget for short context: %d", budget)
}

func TestAdaptiveBudgetLongContext(t *testing.T) {
	longContext := ""
	for i := 0; i < 1000; i++ {
		longContext += "a"
	}

	budget := cognition.AdaptiveBudget(longContext, 3, 0.8, 1024)
	t.Logf("Budget for long context: %d", budget)
	if budget > 32000 {
		t.Errorf("expected budget capped at 32000, got %d", budget)
	}
}

func TestAdaptiveBudgetMaxCap(t *testing.T) {
	budget := cognition.AdaptiveBudget("test", 100, 1.0, 20000)
	if budget > 32000 {
		t.Errorf("expected budget capped at 32000, got %d", budget)
	}
}

func TestAdaptiveBudgetZeroBase(t *testing.T) {
	budget := cognition.AdaptiveBudget("test", 0, 0, 0)
	if budget < 0 {
		t.Errorf("expected non-negative budget, got %d", budget)
	}
}
