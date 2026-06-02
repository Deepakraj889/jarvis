package tools

import (
	"context"
	"testing"
)

func TestRegisterMetaTools(t *testing.T) {
	r := NewRegistry()

	metaTools := []string{"tool_test", "tool_create", "tool_search", "tool_stats"}
	for _, name := range metaTools {
		_, ok := r.Get(name)
		if !ok {
			t.Errorf("expected meta tool %q to be registered", name)
		}
	}
}

func TestMetaToolSearch(t *testing.T) {
	r := NewRegistry()
	SetRegistryInstance(r)

	tool, ok := r.Get("tool_search")
	if !ok {
		t.Fatal("expected tool_search to be registered")
	}

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"query": "file",
	})
	if err != nil {
		t.Fatalf("tool_search Execute: %v", err)
	}
	if !result.Success {
		t.Fatalf("tool_search failed: %s", result.Error)
	}

	results, _ := result.Data["results"].([]map[string]interface{})
	count, _ := result.Data["count"].(int)
	if count == 0 {
		t.Error("expected at least one result for 'file' query")
	}
	t.Logf("found %d tools matching 'file'", count)
	for _, r := range results {
		t.Logf("  - %s: %s", r["name"], r["description"])
	}
}

func TestMetaToolSearchEmptyQuery(t *testing.T) {
	r := NewRegistry()
	SetRegistryInstance(r)

	tool, _ := r.Get("tool_search")
	result, err := tool.Execute(context.Background(), map[string]interface{}{})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.Success {
		t.Fatal("expected failure for empty query")
	}
}

func TestMetaToolStats(t *testing.T) {
	r := NewRegistry()
	SetRegistryInstance(r)

	tool, ok := r.Get("tool_stats")
	if !ok {
		t.Fatal("expected tool_stats to be registered")
	}

	result, err := tool.Execute(context.Background(), nil)
	if err != nil {
		t.Fatalf("tool_stats Execute: %v", err)
	}
	if !result.Success {
		t.Fatalf("tool_stats failed: %s", result.Error)
	}

	total, _ := result.Data["total_tools"].(int)
	if total == 0 {
		t.Error("expected at least one tool in stats")
	}
	t.Logf("total tools: %d", total)
}

func TestMetaToolTest(t *testing.T) {
	r := NewRegistry()
	SetRegistryInstance(r)

	tool, ok := r.Get("tool_test")
	if !ok {
		t.Fatal("expected tool_test to be registered")
	}

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"name": "system_info",
	})
	if err != nil {
		t.Fatalf("tool_test Execute: %v", err)
	}
	if !result.Success {
		t.Fatalf("tool_test failed: %s", result.Error)
	}

	res, _ := result.Data["result"].(*Result)
	if res == nil || !res.Success {
		t.Error("expected system_info to succeed")
	}
}

func TestMetaToolTestNotFound(t *testing.T) {
	r := NewRegistry()
	SetRegistryInstance(r)

	tool, _ := r.Get("tool_test")
	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"name": "nonexistent_tool",
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.Success {
		t.Fatal("expected failure for nonexistent tool")
	}
}

func TestMetaToolCreate(t *testing.T) {
	r := NewRegistry()
	SetRegistryInstance(r)

	tool, ok := r.Get("tool_create")
	if !ok {
		t.Fatal("expected tool_create to be registered")
	}

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"name":        "test_custom_tool",
		"description": "a test custom tool",
		"command":     "echo custom",
	})
	if err != nil {
		t.Fatalf("tool_create Execute: %v", err)
	}
	if !result.Success {
		t.Fatalf("tool_create failed: %s", result.Error)
	}

	name, _ := result.Data["name"].(string)
	if name != "test_custom_tool" {
		t.Errorf("expected name test_custom_tool, got %s", name)
	}
}

func TestMetaToolCreateMissingFields(t *testing.T) {
	r := NewRegistry()
	SetRegistryInstance(r)

	tool, _ := r.Get("tool_create")
	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"name": "incomplete",
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.Success {
		t.Fatal("expected failure for incomplete tool")
	}
}
