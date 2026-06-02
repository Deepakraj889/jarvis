package immune

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type CorpusEntry struct {
	ID        string    `json:"id"`
	Prompt    string    `json:"prompt"`
	Response  string    `json:"response"`
	Timestamp time.Time `json:"timestamp"`
	Model     string    `json:"model"`
	Tokens    int       `json:"tokens"`
	LatencyMs int       `json:"latency_ms"`
}

type ResponseCorpus struct {
	mu      sync.RWMutex
	entries []CorpusEntry
	path    string
	maxSize int
}

func NewResponseCorpus(storagePath string, maxSize int) *ResponseCorpus {
	c := &ResponseCorpus{
		entries: make([]CorpusEntry, 0, maxSize),
		path:    filepath.Join(storagePath, "test_corpus"),
		maxSize: maxSize,
	}
	c.load()
	return c
}

func (c *ResponseCorpus) Record(entry CorpusEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if entry.ID == "" {
		entry.ID = fmt.Sprintf("corpus-%d", time.Now().UnixNano())
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}

	c.entries = append(c.entries, entry)

	if len(c.entries) > c.maxSize {
		c.entries = c.entries[len(c.entries)-c.maxSize:]
	}

	if len(c.entries) == 1 || len(c.entries)%50 == 0 {
		c.save()
	}
}

func (c *ResponseCorpus) Query(limit int) []CorpusEntry {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if limit > len(c.entries) {
		limit = len(c.entries)
	}

	result := make([]CorpusEntry, limit)
	copy(result, c.entries[len(c.entries)-limit:])
	return result
}

func (c *ResponseCorpus) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

func (c *ResponseCorpus) StaleEntries(days int) []CorpusEntry {
	c.mu.RLock()
	defer c.mu.RUnlock()

	cutoff := time.Now().AddDate(0, 0, -days)

	var stale []CorpusEntry
	for _, e := range c.entries {
		if e.Timestamp.Before(cutoff) {
			stale = append(stale, e)
		}
	}
	return stale
}

func (c *ResponseCorpus) ArchiveStale(days int) int {
	stale := c.StaleEntries(days)
	if len(stale) == 0 {
		return 0
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	staleIDs := make(map[string]bool)
	for _, e := range stale {
		staleIDs[e.ID] = true
	}

	var kept []CorpusEntry
	for _, e := range c.entries {
		if !staleIDs[e.ID] {
			kept = append(kept, e)
		}
	}

	archived := len(c.entries) - len(kept)
	c.entries = kept
	c.save()

	return archived
}

func (c *ResponseCorpus) load() {
	data, err := os.ReadFile(c.path)
	if err != nil {
		return
	}

	var all struct {
		Entries []CorpusEntry `json:"entries"`
	}

	if err := json.Unmarshal(data, &all); err != nil {
		return
	}

	c.entries = all.Entries
	if c.entries == nil {
		c.entries = make([]CorpusEntry, 0, c.maxSize)
	}
}

func (c *ResponseCorpus) save() {
	data := struct {
		Entries []CorpusEntry `json:"entries"`
	}{
		Entries: c.entries,
	}

	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}

	os.MkdirAll(filepath.Dir(c.path), 0700)
	os.WriteFile(c.path, raw, 0600)
}
