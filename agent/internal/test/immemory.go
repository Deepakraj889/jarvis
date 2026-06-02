package test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type MemoryEntry struct {
	Signature  string    `json:"signature"`
	Failure    string    `json:"failure"`
	Resolution string    `json:"resolution"`
	Count      int       `json:"count"`
	FirstSeen  time.Time `json:"first_seen"`
	LastSeen   time.Time `json:"last_seen"`
}

type ImmuneMemory struct {
	mu      sync.Mutex
	entries []MemoryEntry
	path    string
}

func NewImmuneMemory(path string) *ImmuneMemory {
	im := &ImmuneMemory{
		entries: make([]MemoryEntry, 0),
		path:    filepath.Join(path, "immune_memory.json"),
	}
	im.load()
	return im
}

func (im *ImmuneMemory) Record(signature, failure, resolution string) {
	im.mu.Lock()
	defer im.mu.Unlock()

	now := time.Now()
	for i, entry := range im.entries {
		if entry.Signature == signature {
			im.entries[i].Count++
			im.entries[i].LastSeen = now
			if resolution != "" {
				im.entries[i].Resolution = resolution
			}
			im.save()
			return
		}
	}

	im.entries = append(im.entries, MemoryEntry{
		Signature:  signature,
		Failure:    failure,
		Resolution: resolution,
		Count:      1,
		FirstSeen:  now,
		LastSeen:   now,
	})
	im.save()
}

func (im *ImmuneMemory) Recognize(signature string) *MemoryEntry {
	im.mu.Lock()
	defer im.mu.Unlock()

	for _, entry := range im.entries {
		if entry.Signature == signature {
			return &MemoryEntry{
				Signature:  entry.Signature,
				Failure:    entry.Failure,
				Resolution: entry.Resolution,
				Count:      entry.Count,
				FirstSeen:  entry.FirstSeen,
				LastSeen:   entry.LastSeen,
			}
		}
	}
	return nil
}

func (im *ImmuneMemory) GetFrequent(minCount int) []MemoryEntry {
	im.mu.Lock()
	defer im.mu.Unlock()

	var result []MemoryEntry
	for _, entry := range im.entries {
		if entry.Count >= minCount {
			result = append(result, entry)
		}
	}
	return result
}

func (im *ImmuneMemory) Count() int {
	im.mu.Lock()
	defer im.mu.Unlock()
	return len(im.entries)
}

func (im *ImmuneMemory) load() {
	data, err := os.ReadFile(im.path)
	if err != nil {
		return
	}

	var all struct {
		Entries []MemoryEntry `json:"entries"`
	}

	if err := json.Unmarshal(data, &all); err != nil {
		return
	}

	im.entries = all.Entries
	if im.entries == nil {
		im.entries = make([]MemoryEntry, 0)
	}
}

func (im *ImmuneMemory) save() {
	data := struct {
		Entries []MemoryEntry `json:"entries"`
	}{
		Entries: im.entries,
	}

	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}

	os.MkdirAll(filepath.Dir(im.path), 0700)
	os.WriteFile(im.path, raw, 0600)
}
