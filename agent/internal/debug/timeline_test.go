package debug

import (
	"testing"
)

func TestNewTimeline(t *testing.T) {
	tl := NewTimeline(100)
	if tl == nil {
		t.Fatal("expected Timeline")
	}
}

func TestTimelineAdd(t *testing.T) {
	tl := NewTimeline(100)
	tl.Add("user_input", "test input", "detail")
	if tl.Count() != 1 {
		t.Errorf("expected 1 entry, got %d", tl.Count())
	}
}

func TestTimelineRecent(t *testing.T) {
	tl := NewTimeline(100)
	tl.Add("user_input", "first", "detail 1")
	tl.Add("agent_response", "second", "detail 2")
	tl.Add("tool_call", "third", "detail 3")

	recent := tl.Recent(2)
	if len(recent) != 2 {
		t.Errorf("expected 2 recent entries, got %d", len(recent))
	}
	if recent[0].Summary != "second" {
		t.Errorf("expected 'second' as first recent, got %q", recent[0].Summary)
	}
}

func TestTimelineByType(t *testing.T) {
	tl := NewTimeline(100)
	tl.Add("user_input", "hi", "")
	tl.Add("agent_response", "hello", "")
	tl.Add("user_input", "how are you", "")
	tl.Add("error", "something broke", "")

	userEntries := tl.ByType("user_input", 10)
	if len(userEntries) != 2 {
		t.Errorf("expected 2 user_input entries, got %d", len(userEntries))
	}
}

func TestTimelineByTypeLimited(t *testing.T) {
	tl := NewTimeline(100)
	tl.Add("error", "err 1", "")
	tl.Add("error", "err 2", "")
	tl.Add("error", "err 3", "")
	tl.Add("error", "err 4", "")
	tl.Add("error", "err 5", "")

	errors := tl.ByType("error", 3)
	if len(errors) != 3 {
		t.Errorf("expected 3 error entries, got %d", len(errors))
	}
}

func TestTimelineMaxSize(t *testing.T) {
	tl := NewTimeline(3)
	tl.Add("a", "1", "")
	tl.Add("b", "2", "")
	tl.Add("c", "3", "")
	tl.Add("d", "4", "")

	if tl.Count() != 3 {
		t.Errorf("expected 3 entries (max size), got %d", tl.Count())
	}
}

func TestTimelineEntryTypes(t *testing.T) {
	tl := NewTimeline(100)
	tl.Add("user_input", "", "")
	tl.Add("agent_response", "", "")
	tl.Add("tool_call", "", "")
	tl.Add("decision", "", "")
	tl.Add("error", "", "")

	if tl.Count() != 5 {
		t.Errorf("expected 5 entries, got %d", tl.Count())
	}
}

func TestTimelineByTypeNoMatch(t *testing.T) {
	tl := NewTimeline(100)
	tl.Add("user_input", "hello", "")

	result := tl.ByType("decision", 10)
	if len(result) != 0 {
		t.Errorf("expected 0 decision entries, got %d", len(result))
	}
}

func TestTimelineRecentEmpty(t *testing.T) {
	tl := NewTimeline(100)
	recent := tl.Recent(5)
	if len(recent) != 0 {
		t.Errorf("expected 0 recent entries on empty timeline, got %d", len(recent))
	}
}
