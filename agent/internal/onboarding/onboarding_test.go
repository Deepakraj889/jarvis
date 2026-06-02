package onboarding

import (
	"os"
	"testing"
)

func TestAutoDiscoverNew(t *testing.T) {
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", os.TempDir())
	defer os.Setenv("HOME", oldHome)

	f := NewFlow()
	result := f.AutoDiscover()

	t.Logf("AutoDiscover result: mode=%s, hasConfig=%v", result.Mode, result.HasConfig)
}

func TestExpressSetup(t *testing.T) {
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", os.TempDir())
	defer os.Setenv("HOME", oldHome)

	f := NewFlow()
	err := f.ExpressSetup("TestUser", "", "https://api.openai.com/v1", "gpt-4o")
	if err != nil {
		t.Fatalf("ExpressSetup: %v", err)
	}

	result := f.AutoDiscover()
	if result.Mode != "ready" {
		t.Logf("mode: %s", result.Mode)
	}
	if result.UserName != "TestUser" {
		t.Errorf("expected TestUser, got %s", result.UserName)
	}
}

func TestDemoMode(t *testing.T) {
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", os.TempDir())
	defer os.Setenv("HOME", oldHome)

	f := NewFlow()
	cfg := f.DemoMode()

	if cfg == nil {
		t.Fatal("expected config")
	}
	if cfg.UserName == "" {
		t.Error("expected user name")
	}
}

func TestWelcome(t *testing.T) {
	msg := Welcome()
	if msg == "" {
		t.Error("expected welcome message")
	}
}

func TestIsExpressCompatible(t *testing.T) {
	f := NewFlow()
	compatible := f.IsExpressCompatible()
	t.Logf("Express compatible: %v", compatible)
}

func TestExtractEndpointID(t *testing.T) {
	id := extractEndpointID("https://api.openai.com/v1")
	if id != "api_openai_com" {
		t.Errorf("expected 'api_openai_com', got %s", id)
	}
}
