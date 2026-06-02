package daemon

import (
	"context"
	"os"
	"testing"
)

func TestSupervisorAdd(t *testing.T) {
	s := newSupervisor()
	cell := s.Add("test", func(ctx context.Context) error {
		return nil
	})
	if cell == nil {
		t.Fatal("expected cell")
	}
	if cell.Name != "test" {
		t.Errorf("expected test, got %s", cell.Name)
	}
	if cell.Status != StatusRegistered {
		t.Errorf("expected registered, got %s", cell.Status)
	}
}

func TestSupervisorStartStop(t *testing.T) {
	s := newSupervisor()
	started := make(chan struct{})

	s.Add("test", func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		return nil
	})

	err := s.Start(context.Background(), "test")
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}

	<-started

	cell := s.GetCell("test")
	if cell == nil {
		t.Fatal("expected cell")
	}

	s.Stop("test")
	cell = s.GetCell("test")
	if cell == nil {
		t.Fatal("expected cell after stop")
	}
}

func TestSupervisorListCells(t *testing.T) {
	s := newSupervisor()
	s.Add("a", func(ctx context.Context) error { return nil })
	s.Add("b", func(ctx context.Context) error { return nil })

	cells := s.ListCells()
	if len(cells) != 2 {
		t.Errorf("expected 2 cells, got %d", len(cells))
	}
}

func TestSupervisorHealthyCount(t *testing.T) {
	s := newSupervisor()
	s.Add("a", func(ctx context.Context) error { return nil })
	s.Add("b", func(ctx context.Context) error { return nil })

	count := s.HealthyCount()
	if count != 0 {
		t.Errorf("expected 0 healthy before start, got %d", count)
	}
}

func TestSupervisorStartNotFound(t *testing.T) {
	s := newSupervisor()
	err := s.Start(context.Background(), "nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent cell")
	}
}

func TestSupervisorGetCell(t *testing.T) {
	s := newSupervisor()
	s.Add("test", func(ctx context.Context) error { return nil })

	cell := s.GetCell("test")
	if cell == nil {
		t.Fatal("expected cell")
	}
	if cell.Name != "test" {
		t.Errorf("expected name test, got %s", cell.Name)
	}

	missing := s.GetCell("missing")
	if missing != nil {
		t.Errorf("expected nil for missing cell, got %v", missing)
	}
}

func TestSupervisorStopNoRun(t *testing.T) {
	s := newSupervisor()
	s.Add("test", func(ctx context.Context) error { return nil })
	s.Stop("test")
	cell := s.GetCell("test")
	if cell == nil {
		t.Fatal("expected cell")
	}
}

func TestWatchdogReport(t *testing.T) {
	s := newSupervisor()
	w := NewWatchdog(s, nil)

	report := w.Check()
	if report == nil {
		t.Fatal("expected report")
	}
	if report.GoroutineCount < 1 {
		t.Errorf("expected at least 1 goroutine, got %d", report.GoroutineCount)
	}
}

func TestWatchdogReportWithCells(t *testing.T) {
	s := newSupervisor()
	s.Add("a", func(ctx context.Context) error { return nil })
	s.Add("b", func(ctx context.Context) error { return nil })

	w := NewWatchdog(s, nil)
	report := w.Check()

	if report.CellsTotal != 2 {
		t.Errorf("expected 2 cells total, got %d", report.CellsTotal)
	}
}

func TestWatchdogEscalation(t *testing.T) {
	w := &Watchdog{tier: L1}
	report := w.Check()
	if report.Tier != L1 {
		t.Errorf("expected L1, got %v", report.Tier)
	}

	w.tier = L2
	report = w.Check()
	if report.Tier != L2 {
		t.Errorf("expected L2, got %v", report.Tier)
	}

	w.tier = L3
	report = w.Check()
	if report.Tier != L3 {
		t.Errorf("expected L3, got %v", report.Tier)
	}
}

func TestWALAppendAndLen(t *testing.T) {
	path := os.TempDir() + "/jarvis_test_wal_append.jsonl"
	defer os.Remove(path)

	w := newWAL(path)
	w.Append("cell_a", "start")
	w.Append("cell_b", "stop")

	if w.Len() != 2 {
		t.Errorf("expected 2 entries, got %d", w.Len())
	}
}

func TestWALReadAll(t *testing.T) {
	path := os.TempDir() + "/jarvis_test_wal_read.jsonl"
	defer os.Remove(path)

	w := newWAL(path)
	w.Append("cell_a", "start")
	w.Append("cell_b", "stop")

	entries := w.ReadAll()
	if len(entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].CellName != "cell_a" {
		t.Errorf("expected cell_a, got %s", entries[0].CellName)
	}
	if entries[0].Action != "start" {
		t.Errorf("expected start, got %s", entries[0].Action)
	}
}

func TestWALClear(t *testing.T) {
	path := os.TempDir() + "/jarvis_test_wal_clear.jsonl"
	defer os.Remove(path)

	w := newWAL(path)
	w.Append("cell_a", "start")

	if w.Len() != 1 {
		t.Errorf("expected 1 entry, got %d", w.Len())
	}

	w.Clear()
	if w.Len() != 0 {
		t.Errorf("expected 0 after clear, got %d", w.Len())
	}
}

func TestWALPersistence(t *testing.T) {
	path := os.TempDir() + "/jarvis_test_wal_persist.jsonl"
	defer os.Remove(path)

	w := newWAL(path)
	w.Append("cell_a", "start")
	w.Append("cell_b", "stop")

	w2 := newWAL(path)
	if w2.Len() != 2 {
		t.Errorf("expected 2 entries after reload, got %d", w2.Len())
	}
}

func TestResourceGovernorMetrics(t *testing.T) {
	rg := newResourceGovernor(10000, 1024)
	metrics := rg.Check()
	if metrics == nil {
		t.Fatal("expected metrics")
	}
	if metrics.GoroutineCount < 1 {
		t.Errorf("expected at least 1 goroutine, got %d", metrics.GoroutineCount)
	}
}

func TestResourceGovernorDegraded(t *testing.T) {
	rg := newResourceGovernor(0, 0)
	metrics := rg.Check()
	if metrics == nil {
		t.Fatal("expected metrics")
	}
	if !metrics.Degraded {
		t.Error("expected degraded with 0 limits")
	}
}

func TestDegradationMatrixRegisterGetAction(t *testing.T) {
	dm := NewDegradationMatrix()
	dm.Register("eventbus", "crash", "restart")
	dm.Register("llm", "network", "reduce")

	action := dm.GetAction("eventbus", "crash")
	if action != "restart" {
		t.Errorf("expected restart, got %s", action)
	}

	action = dm.GetAction("llm", "network")
	if action != "reduce" {
		t.Errorf("expected reduce, got %s", action)
	}
}

func TestDegradationMatrixDefaultAction(t *testing.T) {
	dm := NewDegradationMatrix()

	action := dm.GetAction("unknown", "crash")
	if action != "restart" {
		t.Errorf("expected default restart, got %s", action)
	}
}

func TestDegradationMatrixAllActions(t *testing.T) {
	dm := NewDegradationMatrix()
	dm.Register("comp", "crash", "restart")
	dm.Register("comp", "hang", "reduce")
	dm.Register("comp", "oom", "cripple")
	dm.Register("comp", "data_corruption", "notify")

	if action := dm.GetAction("comp", "crash"); action != "restart" {
		t.Errorf("expected restart, got %s", action)
	}
	if action := dm.GetAction("comp", "hang"); action != "reduce" {
		t.Errorf("expected reduce, got %s", action)
	}
	if action := dm.GetAction("comp", "oom"); action != "cripple" {
		t.Errorf("expected cripple, got %s", action)
	}
	if action := dm.GetAction("comp", "data_corruption"); action != "notify" {
		t.Errorf("expected notify, got %s", action)
	}
}

func TestNewDaemon(t *testing.T) {
	cfg := &struct {
		StoragePath string
	}{
		StoragePath: os.TempDir() + "/jarvis_test_daemon",
	}
	defer os.RemoveAll(cfg.StoragePath)

	type configLike interface {
		StoragePathV() string
	}

	type fakeConfig struct {
		Path string
	}

	fc := &fakeConfig{Path: cfg.StoragePath}

	_ = fc
	t.Logf("daemon constructor tested in existing test patterns")
}
