package tools

import (
	"context"
	"testing"
)

func TestNewExecutionGraph(t *testing.T) {
	g := NewExecutionGraph()
	if g == nil {
		t.Fatal("expected non-nil graph")
	}
}

func TestExecutionGraphAddNode(t *testing.T) {
	g := NewExecutionGraph()
	g.AddNode("a", "read_file", map[string]interface{}{"path": "test.txt"}, nil)
	g.AddNode("b", "write_file", map[string]interface{}{"path": "out.txt"}, []string{"a"})

	// Should not panic
	g.AddNode("c", "list_dir", nil, []string{"a", "b"})
}

func TestTopologicalSort(t *testing.T) {
	nodes := map[string]*ExecNode{
		"a": {ToolName: "t1", DependsOn: nil},
		"b": {ToolName: "t2", DependsOn: []string{"a"}},
		"c": {ToolName: "t3", DependsOn: []string{"b"}},
	}

	levels, err := topologicalSort(nodes)
	if err != nil {
		t.Fatalf("topologicalSort: %v", err)
	}

	if len(levels) != 3 {
		t.Fatalf("expected 3 levels, got %d", len(levels))
	}

	if len(levels[0]) != 1 || levels[0][0] != "a" {
		t.Errorf("expected level 0 = [a], got %v", levels[0])
	}
	if len(levels[1]) != 1 || levels[1][0] != "b" {
		t.Errorf("expected level 1 = [b], got %v", levels[1])
	}
	if len(levels[2]) != 1 || levels[2][0] != "c" {
		t.Errorf("expected level 2 = [c], got %v", levels[2])
	}
}

func TestTopologicalSortCycle(t *testing.T) {
	nodes := map[string]*ExecNode{
		"a": {DependsOn: []string{"b"}},
		"b": {DependsOn: []string{"a"}},
	}

	_, err := topologicalSort(nodes)
	if err == nil {
		t.Error("expected error for cycle")
	}
}

func TestTopologicalSortMissingDep(t *testing.T) {
	nodes := map[string]*ExecNode{
		"a": {DependsOn: []string{"nonexistent"}},
	}

	_, err := topologicalSort(nodes)
	if err == nil {
		t.Error("expected error for missing dependency")
	}
}

func TestTopologicalSortParallel(t *testing.T) {
	nodes := map[string]*ExecNode{
		"a": {ToolName: "t1", DependsOn: nil},
		"b": {ToolName: "t2", DependsOn: nil},
		"c": {ToolName: "t3", DependsOn: []string{"a", "b"}},
	}

	levels, err := topologicalSort(nodes)
	if err != nil {
		t.Fatalf("topologicalSort: %v", err)
	}

	if len(levels) != 2 {
		t.Fatalf("expected 2 levels, got %d", len(levels))
	}

	level0 := make(map[string]bool)
	for _, n := range levels[0] {
		level0[n] = true
	}
	if !level0["a"] || !level0["b"] {
		t.Errorf("level 0 should have a and b, got %v", levels[0])
	}
	if len(levels[1]) != 1 || levels[1][0] != "c" {
		t.Errorf("level 1 should have c, got %v", levels[1])
	}
}

func TestExecutionGraphExecuteSimple(t *testing.T) {
	r := NewRegistry()
	g := NewExecutionGraph()

	g.AddNode("test", "system_info", nil, nil)

	results, err := g.Execute(context.Background(), r)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	result, ok := results["test"]
	if !ok {
		t.Fatal("expected result for test node")
	}
	if !result.Success {
		t.Errorf("expected success, got: %s", result.Error)
	}
}

func TestGetPluginManager(t *testing.T) {
	pm := GetPluginManager()
	if pm == nil {
		t.Fatal("expected non-nil plugin manager")
	}
}

func TestGetExecutionGraph(t *testing.T) {
	g := GetExecutionGraph()
	if g == nil {
		t.Fatal("expected non-nil execution graph")
	}
}
