package agent

import (
	"context"
	"testing"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/config"
)

func TestNewAgent(t *testing.T) {
	cfg := config.Default()
	cfg.UserName = "TestUser"

	a, err := New(cfg)
	if err != nil {
		t.Fatalf("New agent: %v", err)
	}
	if a == nil {
		t.Fatal("expected agent")
	}
	if a.Cfg.UserName != "TestUser" {
		t.Errorf("expected TestUser, got %s", a.Cfg.UserName)
	}
	if a.Bus == nil {
		t.Error("expected event bus")
	}
	if a.Tools == nil {
		t.Error("expected tool registry")
	}
	if a.Memory == nil {
		t.Error("expected memory")
	}
	if a.Pool == nil {
		t.Error("expected gene pool")
	}
	if a.Graph == nil {
		t.Error("expected commitment graph")
	}
	if a.Narrator == nil {
		t.Error("expected narrator")
	}
	if a.Drive == nil {
		t.Error("expected drive system")
	}
	if a.Queue == nil {
		t.Error("expected communication queue")
	}
	if a.Vault == nil {
		t.Error("expected vault")
	}
	if a.Debug == nil {
		t.Error("expected panopticon")
	}
	if a.Health == nil {
		t.Error("expected health monitor")
	}
}

func TestAgentRunContextCancel(t *testing.T) {
	cfg := config.Default()
	cfg.UserName = "TestAgent"

	a, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err = a.Run(ctx)
	if err != nil && err != context.Canceled && err != context.DeadlineExceeded {
		t.Fatalf("Run: %v", err)
	}
}

func TestAgentComponentsCreated(t *testing.T) {
	cfg := config.Default()
	cfg.UserName = "CompTest"

	a, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if a.Thinker == nil {
		t.Error("expected thinker")
	}
	if a.MetaCog == nil {
		t.Error("expected meta cognition")
	}
}

func TestAgentEventLoopRuns(t *testing.T) {
	cfg := config.Default()
	cfg.UserName = "LoopTest"

	a, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- a.Run(ctx)
	}()

	select {
	case err := <-done:
		if err != nil && err != context.DeadlineExceeded && err != context.Canceled {
			t.Errorf("Run error: %v", err)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("Run did not return after context timeout")
	}
}
