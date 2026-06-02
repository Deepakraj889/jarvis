package debug

import (
	"sync"
	"time"
)

type TimelineEntry struct {
	Timestamp time.Time
	Type      string
	Summary   string
	Detail    string
}

type Timeline struct {
	mu      sync.Mutex
	entries []TimelineEntry
	maxSize int
}

func NewTimeline(maxSize int) *Timeline {
	return &Timeline{
		entries: make([]TimelineEntry, 0, maxSize),
		maxSize: maxSize,
	}
}

func (t *Timeline) Add(entryType, summary, detail string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	entry := TimelineEntry{
		Timestamp: time.Now(),
		Type:      entryType,
		Summary:   summary,
		Detail:    detail,
	}

	t.entries = append(t.entries, entry)

	if len(t.entries) > t.maxSize {
		t.entries = t.entries[len(t.entries)-t.maxSize:]
	}
}

func (t *Timeline) Recent(n int) []TimelineEntry {
	t.mu.Lock()
	defer t.mu.Unlock()

	if n > len(t.entries) {
		n = len(t.entries)
	}

	result := make([]TimelineEntry, n)
	copy(result, t.entries[len(t.entries)-n:])
	return result
}

func (t *Timeline) ByType(entryType string, n int) []TimelineEntry {
	t.mu.Lock()
	defer t.mu.Unlock()

	var filtered []TimelineEntry
	for i := len(t.entries) - 1; i >= 0 && len(filtered) < n; i-- {
		if t.entries[i].Type == entryType {
			filtered = append(filtered, t.entries[i])
		}
	}

	result := make([]TimelineEntry, len(filtered))
	for i, e := range filtered {
		result[len(filtered)-1-i] = e
	}
	return result
}

func (t *Timeline) Count() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.entries)
}
