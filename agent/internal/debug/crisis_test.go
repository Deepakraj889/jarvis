package debug

import (
	"testing"
)

func TestNewCrisisViewer(t *testing.T) {
	cv := NewCrisisViewer(nil)
	if cv == nil {
		t.Fatal("expected CrisisViewer")
	}
}

func TestCrisisViewerReport(t *testing.T) {
	cv := NewCrisisViewer(nil)
	cv.Report(CrisisWarning, "test warning")
	if cv.Count() != 1 {
		t.Errorf("expected 1 event, got %d", cv.Count())
	}
}

func TestCrisisViewerActiveCrises(t *testing.T) {
	cv := NewCrisisViewer(nil)
	cv.Report(CrisisWarning, "warning 1")
	cv.Report(CrisisAlert, "alert 1")

	active := cv.ActiveCrises()
	if len(active) != 2 {
		t.Errorf("expected 2 active crises, got %d", len(active))
	}
}

func TestCrisisViewerResolve(t *testing.T) {
	cv := NewCrisisViewer(nil)
	cv.Report(CrisisWarning, "resolvable issue")

	events := cv.Events()
	if len(events) == 0 {
		t.Fatal("expected at least one event")
	}

	cv.Resolve(events[0].ID, "fixed it")
	active := cv.ActiveCrises()
	if len(active) != 0 {
		t.Errorf("expected 0 active after resolve, got %d", len(active))
	}
}

func TestCrisisViewerSummary(t *testing.T) {
	cv := NewCrisisViewer(nil)
	cv.Report(CrisisWarning, "warn")
	cv.Report(CrisisAlert, "alert")
	cv.Report(CrisisCritical, "critical")

	summary := cv.Summary()
	if summary == "" {
		t.Error("expected non-empty summary")
	}
}

func TestCrisisViewerAlertFn(t *testing.T) {
	alerted := false
	cv := NewCrisisViewer(func(level CrisisLevel, message string) {
		alerted = true
	})
	cv.Report(CrisisAlert, "should alert")
	if !alerted {
		t.Error("expected alert function to be called for L2+")
	}
}

func TestCrisisViewerNoAlertForWarning(t *testing.T) {
	alerted := false
	cv := NewCrisisViewer(func(level CrisisLevel, message string) {
		alerted = true
	})
	cv.Report(CrisisWarning, "should not alert")
	if alerted {
		t.Error("alert function should not be called for warning")
	}
}

func TestCrisisViewerCriticalTriggersRecovery(t *testing.T) {
	cv := NewCrisisViewer(nil)
	cv.Report(CrisisCritical, "emergency")

	events := cv.Events()
	if len(events) == 0 {
		t.Fatal("expected events")
	}
	if !events[0].Resolved {
		t.Error("expected critical event to be auto-resolved with emergency recovery")
	}
}

func TestCrisisViewerLevelString(t *testing.T) {
	if CrisisNone.String() != "none" {
		t.Errorf("expected 'none', got %s", CrisisNone.String())
	}
	if CrisisWarning.String() != "warning" {
		t.Errorf("expected 'warning', got %s", CrisisWarning.String())
	}
	if CrisisAlert.String() != "alert" {
		t.Errorf("expected 'alert', got %s", CrisisAlert.String())
	}
	if CrisisCritical.String() != "critical" {
		t.Errorf("expected 'critical', got %s", CrisisCritical.String())
	}
}

func TestCrisisViewerMultipleReports(t *testing.T) {
	cv := NewCrisisViewer(nil)
	cv.Report(CrisisWarning, "w1")
	cv.Report(CrisisWarning, "w2")
	cv.Report(CrisisAlert, "a1")
	cv.Report(CrisisCritical, "c1")

	if cv.Count() != 4 {
		t.Errorf("expected 4 events, got %d", cv.Count())
	}
}
