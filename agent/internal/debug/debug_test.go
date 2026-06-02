package debug

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPanopticonNew(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_panopticon")
	defer os.RemoveAll(path)

	p := NewPanopticon(path)
	if p == nil {
		t.Fatal("expected panopticon")
	}
	defer p.Close()
}

func TestPanopticonRecord(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_panopticon2")
	defer os.RemoveAll(path)

	p := NewPanopticon(path)
	p.Record(EventRecord{Type: "test", Source: "test", Detail: "hello"})
	p.Close()
}

func TestPanopticonTrace(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_panopticon3")
	defer os.RemoveAll(path)

	p := NewPanopticon(path)
	p.Record(EventRecord{Type: "step1", TraceID: 1, Detail: "first"})
	p.Record(EventRecord{Type: "step2", TraceID: 1, Detail: "second"})

	chain := p.Trace(1)
	if len(chain) != 2 {
		t.Errorf("expected 2 events in trace, got %d", len(chain))
	}
}

func TestPanopticonExplain(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_panopticon4")
	defer os.RemoveAll(path)

	p := NewPanopticon(path)
	p.Record(EventRecord{Type: "test", Source: "src", Detail: "detail"})

	events := p.QueryBySource("src", 1)
	if len(events) == 0 {
		t.Fatal("expected at least one event")
	}

	explanation := p.Explain(events[0].ID)
	if explanation == "" || explanation == "event not found" {
		t.Error("expected explanation")
	}
}

func TestPanopticonSnapshot(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_panopticon5")
	defer os.RemoveAll(path)

	p := NewPanopticon(path)
	p.Record(EventRecord{Type: "email", Source: "imap"})

	snapshot := p.Snapshot()
	if snapshot == "" {
		t.Error("expected snapshot")
	}
}

func TestPanopticonHealth(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_panopticon6")
	defer os.RemoveAll(path)

	p := NewPanopticon(path)
	report := p.Health()
	if !report.Healthy {
		t.Log("health report shows issues (expected with no events)")
	}
}

func TestPanopticonDriftReport(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_panopticon7")
	defer os.RemoveAll(path)

	p := NewPanopticon(path)
	for i := 0; i < 20; i++ {
		p.Record(EventRecord{Type: "test", Source: "src"})
	}

	report := p.DriftReport()
	if report == "" {
		t.Error("expected drift report")
	}
}

func TestPanopticonQueryBySource(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_panopticon8")
	defer os.RemoveAll(path)

	p := NewPanopticon(path)
	p.Record(EventRecord{Type: "a", Source: "alpha"})
	p.Record(EventRecord{Type: "b", Source: "beta"})

	alpha := p.QueryBySource("alpha", 10)
	if len(alpha) != 1 {
		t.Errorf("expected 1 alpha event, got %d", len(alpha))
	}
}

func TestHealthMonitorCheck(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_health")
	defer os.RemoveAll(path)

	hm := NewHealthMonitor(nil, nil, nil)
	report := hm.Check()

	if report.Timestamp.IsZero() {
		t.Error("expected timestamp")
	}
}

func TestHealthMonitorSummary(t *testing.T) {
	hm := NewHealthMonitor(nil, nil, nil)
	summary := hm.Summary()
	if summary == "" {
		t.Error("expected summary")
	}
}

func TestHealthMonitorEndpointLatency(t *testing.T) {
	hm := NewHealthMonitor(nil, nil, nil)

	hm.RecordEndpointLatency(time.Second, true)
	hm.RecordEndpointLatency(2*time.Second, true)
	hm.RecordEndpointLatency(500*time.Millisecond, false)

	report := hm.Check()
	if report.EndpointSuccess <= 0 {
		t.Errorf("expected positive success rate, got %.2f", report.EndpointSuccess)
	}
}

func TestHealthMonitorCheckCount(t *testing.T) {
	hm := NewHealthMonitor(nil, nil, nil)
	hm.Check()
	hm.Check()

	if hm.CheckCount() != 2 {
		t.Errorf("expected 2 checks, got %d", hm.CheckCount())
	}
}

func TestHealthMonitorBackupStatus(t *testing.T) {
	hm := NewHealthMonitor(nil, nil, nil)
	hm.SetBackupStatus("ok")

	report := hm.Check()
	if report.BackupStatus != "ok" {
		t.Errorf("expected 'ok', got %s", report.BackupStatus)
	}
}
