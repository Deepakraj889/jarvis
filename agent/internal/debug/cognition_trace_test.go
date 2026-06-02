package debug

import (
	"testing"
	"time"
)

func TestNewCognitionTracer(t *testing.T) {
	ct := NewCognitionTracer(100)
	if ct == nil {
		t.Fatal("expected CognitionTracer")
	}
}

func TestCognitionTracerRecord(t *testing.T) {
	ct := NewCognitionTracer(100)
	step := CognitionStep{
		NodeID:       1,
		Purpose:      "test step",
		InputTokens:  10,
		OutputTokens: 20,
		Latency:      100 * time.Millisecond,
		Confidence:   0.9,
	}
	ct.Record(step)
	if ct.TraceCount() != 1 {
		t.Errorf("expected 1 trace, got %d", ct.TraceCount())
	}
}

func TestCognitionTracerGetTrace(t *testing.T) {
	ct := NewCognitionTracer(100)
	ct.Record(CognitionStep{NodeID: 42, Purpose: "step 1"})
	ct.Record(CognitionStep{NodeID: 42, Purpose: "step 2"})
	ct.Record(CognitionStep{NodeID: 42, Purpose: "step 3"})

	trace := ct.GetTrace(42)
	if len(trace) != 3 {
		t.Errorf("expected 3 steps, got %d", len(trace))
	}
}

func TestCognitionTracerMultipleNodes(t *testing.T) {
	ct := NewCognitionTracer(100)
	ct.Record(CognitionStep{NodeID: 1, Purpose: "node 1"})
	ct.Record(CognitionStep{NodeID: 2, Purpose: "node 2"})
	ct.Record(CognitionStep{NodeID: 1, Purpose: "node 1 again"})

	if ct.TraceCount() != 2 {
		t.Errorf("expected 2 traces, got %d", ct.TraceCount())
	}
}

func TestCognitionTracerMaxSize(t *testing.T) {
	ct := NewCognitionTracer(2)
	ct.Record(CognitionStep{NodeID: 1, Purpose: "a"})
	ct.Record(CognitionStep{NodeID: 1, Purpose: "b"})
	ct.Record(CognitionStep{NodeID: 1, Purpose: "c"})

	if ct.StepCount(1) != 2 {
		t.Errorf("expected 2 steps (max size), got %d", ct.StepCount(1))
	}
}

func TestCognitionTracerRecentTraces(t *testing.T) {
	ct := NewCognitionTracer(100)
	ct.Record(CognitionStep{NodeID: 10, Purpose: "first"})
	ct.Record(CognitionStep{NodeID: 20, Purpose: "second"})
	ct.Record(CognitionStep{NodeID: 30, Purpose: "third"})

	recent := ct.RecentTraces(2)
	if len(recent) != 2 {
		t.Errorf("expected 2 recent traces, got %d", len(recent))
	}
}

func TestCognitionTracerGetTraceNotFound(t *testing.T) {
	ct := NewCognitionTracer(100)
	trace := ct.GetTrace(999)
	if trace != nil {
		t.Error("expected nil for non-existent trace")
	}
}

func TestCognitionTracerEmptyStepCount(t *testing.T) {
	ct := NewCognitionTracer(100)
	if ct.StepCount(42) != 0 {
		t.Errorf("expected 0 steps for empty node, got %d", ct.StepCount(42))
	}
}

func TestCognitionTracerTimestampDefault(t *testing.T) {
	ct := NewCognitionTracer(100)
	ct.Record(CognitionStep{NodeID: 1, Purpose: "autotimestamp"})

	trace := ct.GetTrace(1)
	if len(trace) != 1 {
		t.Fatal("expected 1 step")
	}
	if trace[0].Timestamp.IsZero() {
		t.Error("expected non-zero timestamp")
	}
}
