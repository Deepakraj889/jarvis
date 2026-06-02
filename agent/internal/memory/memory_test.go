package memory

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/eventbus"
)

func TestT1MemoryStoreAndRecent(t *testing.T) {
	m := NewT1Memory()

	m.Store(Record{Source: "test", Type: "ping", Timestamp: time.Now()})
	m.Store(Record{Source: "test", Type: "pong", Timestamp: time.Now()})

	recent := m.Recent(10)
	if len(recent) != 2 {
		t.Errorf("expected 2 records, got %d", len(recent))
	}
}

func TestT1MemoryQuery(t *testing.T) {
	m := NewT1Memory()

	m.Store(Record{Source: "email", Type: "received", Timestamp: time.Now()})
	m.Store(Record{Source: "system", Type: "info", Timestamp: time.Now()})

	results := m.Query(Query{Source: "email"})
	if len(results) != 1 {
		t.Errorf("expected 1 email record, got %d", len(results))
	}

	results = m.Query(Query{Type: "info"})
	if len(results) != 1 {
		t.Errorf("expected 1 info record, got %d", len(results))
	}
}

func TestT2MemoryStoreAndQuery(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_memory.db")
	defer os.Remove(path)

	m, err := NewT2Memory(path)
	if err != nil {
		t.Fatalf("NewT2Memory: %v", err)
	}

	m.Store(Record{Source: "test", Type: "event1", Timestamp: time.Now()})
	m.Store(Record{Source: "test", Type: "event2", Timestamp: time.Now()})

	results, err := m.Query(Query{Source: "test"})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(results) != 2 {
		t.Errorf("expected 2 records, got %d", len(results))
	}

	m.Close()

	m2, err := NewT2Memory(path)
	if err != nil {
		t.Fatalf("NewT2Memory reload: %v", err)
	}
	results, _ = m2.Query(Query{Source: "test"})
	if len(results) != 2 {
		t.Errorf("expected 2 records after reload, got %d", len(results))
	}
	m2.Close()
}

func TestMemoryIntegration(t *testing.T) {
	storagePath := filepath.Join(os.TempDir(), "jarvis_test_mem")
	defer os.RemoveAll(storagePath)

	mem, err := New(storagePath)
	if err != nil {
		t.Fatalf("New Memory: %v", err)
	}
	defer mem.Close()

	var id eventbus.EventID
	id[0] = 1

	mem.Store(Record{
		ID:        id,
		Source:    "test",
		Type:      "integration",
		Priority:  5,
		Timestamp: time.Now(),
		Summary:   "test record",
	})

	recent, err := mem.Recent(10)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(recent) == 0 {
		t.Fatal("expected recent records")
	}
	if recent[0].Type != "integration" {
		t.Errorf("expected type integration, got %s", recent[0].Type)
	}

	results, err := mem.Query(Query{Source: "test"})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected query results")
	}
}

func TestHNSWIndex(t *testing.T) {
	idx := NewHNSWIndex(100)

	idx.Insert(Record{Type: "email", Priority: 5})
	idx.Insert(Record{Type: "system", Priority: 3})
	idx.Insert(Record{Type: "file", Priority: 7})

	if idx.Len() != 3 {
		t.Errorf("expected 3 vectors, got %d", idx.Len())
	}

	results := idx.Search([]float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8}, 2)
	if len(results) == 0 {
		t.Error("expected search results")
	}
}
