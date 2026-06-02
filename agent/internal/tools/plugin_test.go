package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNewPluginManager(t *testing.T) {
	pm := NewPluginManager()
	if pm == nil {
		t.Fatal("expected non-nil PluginManager")
	}
	if len(pm.List()) != 0 {
		t.Errorf("expected empty plugins, got %d", len(pm.List()))
	}
}

func TestPluginManagerRegisterAndGet(t *testing.T) {
	pm := NewPluginManager()

	tool := &pluginTool{
		name:    "test_plugin",
		desc:    "a test plugin",
		command: "echo hello",
	}

	err := pm.Register(tool)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	got, ok := pm.Get("test_plugin")
	if !ok {
		t.Fatal("expected to find test_plugin")
	}
	if got.Name() != "test_plugin" {
		t.Errorf("expected name test_plugin, got %s", got.Name())
	}

	// duplicate register should fail
	err = pm.Register(tool)
	if err == nil {
		t.Error("expected error on duplicate register")
	}
}

func TestPluginManagerList(t *testing.T) {
	pm := NewPluginManager()

	pm.Register(&pluginTool{name: "p1", desc: "plugin 1", command: "echo 1"})
	pm.Register(&pluginTool{name: "p2", desc: "plugin 2", command: "echo 2"})

	list := pm.List()
	if len(list) != 2 {
		t.Fatalf("expected 2 plugins, got %d", len(list))
	}

	names := make(map[string]bool)
	for _, tl := range list {
		names[tl.Name()] = true
	}
	if !names["p1"] || !names["p2"] {
		t.Errorf("missing plugins: %v", names)
	}
}

func TestPluginManagerLoadFromJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plugins.json")

	plugins := []JSONPlugin{
		{Name: "gp1", Description: "json plugin 1", Command: "echo gp1", Permission: 0, TimeoutSec: 10},
		{Name: "gp2", Description: "json plugin 2", Command: "echo gp2", Permission: 1, TimeoutSec: 30},
	}
	data, _ := json.Marshal(plugins)
	os.WriteFile(path, data, 0644)

	pm := NewPluginManager()
	err := pm.LoadFromJSON(path)
	if err != nil {
		t.Fatalf("LoadFromJSON: %v", err)
	}

	list := pm.List()
	if len(list) != 2 {
		t.Fatalf("expected 2 plugins, got %d", len(list))
	}

	tool, ok := pm.Get("gp1")
	if !ok {
		t.Fatal("expected gp1")
	}
	if tool.Description() != "json plugin 1" {
		t.Errorf("expected 'json plugin 1', got %s", tool.Description())
	}
	if tool.PermissionLevel() != 0 {
		t.Errorf("expected permission 0, got %d", tool.PermissionLevel())
	}
	if tool.Timeout() != 10_000_000_000 {
		t.Errorf("expected timeout 10s, got %v", tool.Timeout())
	}
}

func TestPluginToolExecute(t *testing.T) {
	tool := &pluginTool{
		name:    "echo_test",
		desc:    "echo test",
		command: "echo hello_plugin",
	}

	result, err := tool.Execute(context.Background(), nil)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !result.Success {
		t.Fatalf("expected success, got error: %s", result.Error)
	}
	output, _ := result.Data["output"].(string)
	if output != "hello_plugin\r\n" && output != "hello_plugin\n" {
		t.Logf("output: %q", output)
	}
}

func TestPluginToolEmptyCommand(t *testing.T) {
	tool := &pluginTool{name: "empty", desc: "empty cmd"}
	result, err := tool.Execute(context.Background(), nil)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.Success {
		t.Fatal("expected failure for empty command")
	}
}
