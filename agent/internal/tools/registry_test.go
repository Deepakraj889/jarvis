package tools

import (
	"context"
	"testing"
)

func TestRegistryBuiltinTools(t *testing.T) {
	r := NewRegistry()
	tools := r.List()
	if len(tools) == 0 {
		t.Fatal("expected builtin tools to be registered")
	}

	names := map[string]bool{}
	for _, tool := range tools {
		if names[tool.Name()] {
			t.Errorf("duplicate tool name: %s", tool.Name())
		}
		names[tool.Name()] = true
	}

	expected := []string{"read_file", "write_file", "list_dir", "web_fetch",
		"system_info", "notify", "memory_query", "file_delete", "command_execute"}
	for _, name := range expected {
		if !names[name] {
			t.Errorf("expected tool %q not found", name)
		}
	}
}

func TestGetTool(t *testing.T) {
	r := NewRegistry()
	tool, ok := r.Get("system_info")
	if !ok {
		t.Fatal("expected system_info tool")
	}
	if tool.Name() != "system_info" {
		t.Errorf("expected name system_info, got %s", tool.Name())
	}
}

func TestGetMissingTool(t *testing.T) {
	r := NewRegistry()
	_, ok := r.Get("nonexistent")
	if ok {
		t.Error("expected nonexistent tool to not be found")
	}
}

func TestSystemInfoTool(t *testing.T) {
	r := NewRegistry()
	result, err := r.Execute(context.Background(), "system_info", nil)
	if err != nil {
		t.Fatalf("execute system_info: %v", err)
	}
	if !result.Success {
		t.Fatalf("system_info failed: %s", result.Error)
	}
	if result.Data["os"] == nil {
		t.Error("expected os in system_info result")
	}
}

func TestReadFileTool(t *testing.T) {
	r := NewRegistry()
	result, err := r.Execute(context.Background(), "read_file", map[string]interface{}{
		"path": "registry.go",
	})
	if err != nil {
		t.Fatalf("execute read_file: %v", err)
	}
	if !result.Success {
		t.Fatalf("read_file failed: %s", result.Error)
	}
	if result.Data["content"] == "" {
		t.Error("expected file content")
	}
}

func TestListDirTool(t *testing.T) {
	r := NewRegistry()
	result, err := r.Execute(context.Background(), "list_dir", map[string]interface{}{
		"path": ".",
	})
	if err != nil {
		t.Fatalf("execute list_dir: %v", err)
	}
	if !result.Success {
		t.Fatalf("list_dir failed: %s", result.Error)
	}
	entries, ok := result.Data["entries"].([]string)
	if !ok {
		t.Fatal("expected entries as []string")
	}
	if len(entries) == 0 {
		t.Error("expected at least one entry")
	}
}

func TestPermissionLevels(t *testing.T) {
	r := NewRegistry()

	tests := []struct {
		name     string
		expected int
	}{
		{"read_file", 0},
		{"write_file", 0},
		{"system_info", 0},
		{"file_delete", 1},
		{"command_execute", 2},
	}

	for _, tt := range tests {
		tool, ok := r.Get(tt.name)
		if !ok {
			t.Errorf("tool %q not found", tt.name)
			continue
		}
		if tool.PermissionLevel() != tt.expected {
			t.Errorf("tool %q permission level: expected %d, got %d",
				tt.name, tt.expected, tool.PermissionLevel())
		}
	}
}

func TestToolTimeout(t *testing.T) {
	r := NewRegistry()
	ctx, cancel := context.WithTimeout(context.Background(), 1)
	defer cancel()

	_, err := r.Execute(ctx, "web_fetch", map[string]interface{}{
		"url": "http://localhost:99999",
	})
	if err != nil {
		t.Logf("expected timeout or error: %v", err)
	}
}
