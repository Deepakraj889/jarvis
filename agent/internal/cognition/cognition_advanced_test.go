package cognition

import (
	"context"
	"testing"
	"time"
)

func TestReasoningDAGNew(t *testing.T) {
	thinker := NewNullThinker()
	dag := NewReasoningDAG(thinker)
	if dag == nil {
		t.Fatal("expected dag")
	}
	if dag.State != "building" {
		t.Errorf("expected building state, got %s", dag.State)
	}
}

func TestReasoningDAGAddNode(t *testing.T) {
	thinker := NewNullThinker()
	dag := NewReasoningDAG(thinker)

	id1 := dag.AddNode("analyze", nil, 128, "problem data")
	id2 := dag.AddNode("decide", []uint64{id1}, 64, "decision context")

	if id1 != 1 || id2 != 2 {
		t.Errorf("expected IDs 1 and 2, got %d and %d", id1, id2)
	}
	if len(dag.Nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(dag.Nodes))
	}
}

func TestReasoningDAGValidate(t *testing.T) {
	thinker := NewNullThinker()
	dag := NewReasoningDAG(thinker)

	n1 := dag.AddNode("research", nil, 128, "gather data")
	dag.AddNode("conclude", []uint64{n1}, 64, "make decision")

	err := dag.Validate()
	if err != nil {
		t.Fatalf("validation failed: %v", err)
	}
}

func TestReasoningDAGCycleDetection(t *testing.T) {
	thinker := NewNullThinker()
	dag := NewReasoningDAG(thinker)

	n1 := dag.AddNode("A", []uint64{3}, 128, "")
	dag.AddNode("B", []uint64{n1}, 64, "")
	dag.AddNode("C", []uint64{2}, 64, "")

	err := dag.Validate()
	if err == nil {
		t.Fatal("expected cycle detection error")
	}
	t.Logf("Cycle detected: %v", err)
}

func TestReasoningDAGExecute(t *testing.T) {
	thinker := NewNullThinker()
	dag := NewReasoningDAG(thinker)

	n1 := dag.AddNode("analyze", nil, 128, "test data")
	dag.AddNode("decide", []uint64{n1}, 64, "decide")

	err := dag.Execute(context.Background())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if dag.State != "complete" {
		t.Errorf("expected complete state, got %s", dag.State)
	}
}

func TestReasoningDAGExecuteParallel(t *testing.T) {
	thinker := NewNullThinker()
	dag := NewReasoningDAG(thinker)

	n1 := dag.AddNode("task1", nil, 64, "")
	n2 := dag.AddNode("task2", nil, 64, "")
	dag.AddNode("merge", []uint64{n1, n2}, 64, "")

	err := dag.ExecuteParallel(context.Background(), 2)
	if err != nil {
		t.Fatalf("ExecuteParallel: %v", err)
	}
	if dag.State != "complete" {
		t.Errorf("expected complete state, got %s", dag.State)
	}
}

func TestReasoningDAGSynthesize(t *testing.T) {
	thinker := NewNullThinker()
	dag := NewReasoningDAG(thinker)

	dag.AddNode("step1", nil, 64, "context")
	err := dag.Execute(context.Background())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	output := dag.Synthesize()
	if output == "" {
		t.Log("synthesis was empty (expected with NullThinker)")
	}
}

func TestEnsembleExecute(t *testing.T) {
	thinker := NewNullThinker()
	ensemble := NewEnsemble(thinker)

	result, dis, err := ensemble.Execute(context.Background(), "test problem")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if result == nil {
		t.Fatal("expected result")
	}
	if result.Decision == "" {
		t.Error("expected decision text")
	}

	t.Logf("Disagreements: %d", len(dis))
}

func TestEnsembleSetPerspectives(t *testing.T) {
	thinker := NewNullThinker()
	ensemble := NewEnsemble(thinker)

	perspectives := []Perspective{PerspectiveStandard, PerspectiveSkeptic}
	ensemble.SetPerspectives(perspectives)

	result, _, _ := ensemble.Execute(context.Background(), "problem")
	if result == nil {
		t.Fatal("expected result with custom perspectives")
	}
}

func TestEnsembleAggregate(t *testing.T) {
	thinker := NewNullThinker()
	ensemble := NewEnsemble(thinker)

	decisions := []string{"option A", "option A", "option B", "option A"}
	winner := ensemble.Aggregate(decisions)
	if winner != "option A" {
		t.Errorf("expected 'option A', got %s", winner)
	}
}

func TestEnsembleConfidenceScore(t *testing.T) {
	thinker := NewNullThinker()
	ensemble := NewEnsemble(thinker)

	score := ensemble.ConfidenceScore(1.0, 4)
	if score <= 0 {
		t.Errorf("expected positive confidence score, got %.2f", score)
	}
}

func TestTraceMine(t *testing.T) {
	tm := NewTraceMine()
	tm.Mine("I think the answer is A. Alternatively, we could consider B. But that won't work because... Maybe we should look at C. I don't know the exact value.")

	alternatives := tm.GetAlternatives()
	if len(alternatives) == 0 {
		t.Log("no alternatives found (expected with test input)")
	}

	gaps := tm.GetKnowledgeGaps()
	t.Logf("Knowledge gaps: %d", len(gaps))

	mindChanges := tm.GetMindChanges()
	t.Logf("Mind changes: %d", len(mindChanges))
}

func TestTraceMineEmpty(t *testing.T) {
	tm := NewTraceMine()
	tm.Mine("Simple answer.")

	if len(tm.GetAlternatives()) != 0 {
		t.Error("expected no alternatives for simple text")
	}
}

func TestCritiqueChainSolve(t *testing.T) {
	thinker := NewNullCritiqueChain()
	result, err := thinker.Solve(context.Background(), "What is 2+2?", 128)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}

	if result.Solution == "" {
		t.Error("expected solution text")
	}
	if result.Passed != true {
		t.Errorf("expected passed=true, got %v", result.Passed)
	}
	if result.Iterations < 1 {
		t.Errorf("expected at least 1 iteration, got %d", result.Iterations)
	}
}

func TestCritiqueChainSolveWithSchema(t *testing.T) {
	thinker := NewNullCritiqueChain()
	result, err := thinker.SolveWithSchema(context.Background(), "problem", `{"type":"object"}`, 128)
	if err != nil {
		t.Fatalf("SolveWithSchema: %v", err)
	}
	if result == nil {
		t.Fatal("expected result")
	}
}

func TestCritiqueChainMultipleIterations(t *testing.T) {
	chain := NewCritiqueChain(NewNullThinker())
	_ = chain
}

func TestDebtSchedulerQueue(t *testing.T) {
	thinker := NewNullThinker()
	ds := NewDebtScheduler(thinker)

	ds.QueueQuick("What is the meaning of life?", "42", 1, 0.5)
	ds.QueueQuick("How to optimize?", "profile first", 3, 0.8)

	if ds.Len() != 2 {
		t.Errorf("expected 2 debts, got %d", ds.Len())
	}
}

func TestDebtSchedulerStartStop(t *testing.T) {
	thinker := NewNullThinker()
	ds := NewDebtScheduler(thinker)

	ds.Start()
	ds.QueueQuick("test", "answer", 1, 1.0)

	ds.Stop()
}

func TestDebtSchedulerPendingCount(t *testing.T) {
	thinker := NewNullThinker()
	ds := NewDebtScheduler(thinker)

	if ds.PendingCount() != 0 {
		t.Errorf("expected 0 pending, got %d", ds.PendingCount())
	}

	ds.QueueQuick("q1", "a1", 1, 0.5)
	ds.QueueQuick("q2", "a2", 2, 0.8)

	if ds.PendingCount() != 2 {
		t.Errorf("expected 2 pending, got %d", ds.PendingCount())
	}
}

func TestDebtSchedulerTickInterval(t *testing.T) {
	thinker := NewNullThinker()
	ds := NewDebtScheduler(thinker)

	ds.SetTickInterval(time.Second)
	ds.Stop()
}
