package memory

import (
	"context"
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

	emb := NewLocalEmbedding(16)
	mem, err := New(storagePath, emb)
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
	emb := NewLocalEmbedding(16)
	idx := NewHNSWIndex(100, emb)

	idx.Insert(Record{Type: "email", Priority: 5, Summary: "email message"})
	idx.Insert(Record{Type: "system", Priority: 3, Summary: "system event"})
	idx.Insert(Record{Type: "file", Priority: 7, Summary: "file operation"})

	if idx.Len() != 3 {
		t.Errorf("expected 3 vectors, got %d", idx.Len())
	}

	results := idx.Search([]float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8}, 2)
	if len(results) == 0 {
		t.Error("expected search results")
	}
}

func TestLocalEmbedding(t *testing.T) {
	e := NewLocalEmbedding(32)

	vec1, err := e.Embed("hello world")
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}

	if len(vec1) != 32 {
		t.Errorf("expected dimension 32, got %d", len(vec1))
	}

	if e.Dimension() != 32 {
		t.Errorf("expected Dimension()=32, got %d", e.Dimension())
	}

	vec2, err := e.Embed("hello world")
	if err != nil {
		t.Fatalf("Embed2: %v", err)
	}

	for i := range vec1 {
		if vec1[i] != vec2[i] {
			t.Errorf("deterministic output expected at index %d: %f != %f", i, vec1[i], vec2[i])
			break
		}
	}

	vec3, _ := e.Embed("different text")
	same := true
	for i := range vec1 {
		if vec1[i] != vec3[i] {
			same = false
			break
		}
	}
	if same {
		t.Error("expected different vectors for different texts")
	}
}

func TestLocalEmbeddingEmpty(t *testing.T) {
	e := NewLocalEmbedding(8)
	vec, err := e.Embed("")
	if err != nil {
		t.Fatalf("Embed empty: %v", err)
	}
	if len(vec) != 8 {
		t.Errorf("expected dimension 8, got %d", len(vec))
	}
	norm := 0.0
	for _, v := range vec {
		norm += v * v
	}
	if norm != 0 {
		t.Errorf("expected zero vector for empty string, got norm %f", norm)
	}
}

func TestT3ArchiveRoundTrip(t *testing.T) {
	storagePath := filepath.Join(os.TempDir(), "jarvis_test_t3")
	defer os.RemoveAll(storagePath)

	emb := NewLocalEmbedding(16)
	mem, err := New(storagePath, emb)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer mem.Close()

	oldTime := time.Now().Add(-10 * 24 * time.Hour)
	mem.Store(Record{Source: "old", Type: "archive", Timestamp: oldTime, Summary: "old record"})
	mem.Store(Record{Source: "new", Type: "keep", Timestamp: time.Now(), Summary: "new record"})

	count, err := mem.ArchiveTier3()
	if err != nil {
		t.Fatalf("ArchiveTier3: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 archived record, got %d", count)
	}

	results, err := mem.QueryTier3(Query{Source: "old"})
	if err != nil {
		t.Fatalf("QueryTier3: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result from T3 query, got %d", len(results))
	}
}

func TestT4SemanticGraph(t *testing.T) {
	emb := NewLocalEmbedding(16)
	g := NewSemanticGraph(emb, 100)

	err := g.Insert(Record{Source: "test", Type: "greeting", Summary: "hello world"})
	if err != nil {
		t.Fatalf("Insert: %v", err)
	}
	err = g.Insert(Record{Source: "test", Type: "farewell", Summary: "goodbye world"})
	if err != nil {
		t.Fatalf("Insert2: %v", err)
	}

	if g.Len() != 2 {
		t.Errorf("expected 2 records, got %d", g.Len())
	}

	results, err := g.SearchSimilar("hello", 1)
	if err != nil {
		t.Fatalf("SearchSimilar: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected search results")
	}
}

func TestT5ProcedureCache(t *testing.T) {
	c := NewProcedureCache(3)

	c.Add(ProcedureEntry{Key: "a", Template: "template-a"})
	c.Add(ProcedureEntry{Key: "b", Template: "template-b"})
	c.Add(ProcedureEntry{Key: "c", Template: "template-c"})

	entry, ok := c.Get("a")
	if !ok {
		t.Fatal("expected to find key 'a'")
	}
	if entry.Template != "template-a" {
		t.Errorf("expected template-a, got %s", entry.Template)
	}

	c.Add(ProcedureEntry{Key: "d", Template: "template-d"})

	_, ok = c.Get("a")
	if ok {
		t.Errorf("expected 'a' to be evicted (oldest), but it was found")
	}

	entries := c.List()
	if len(entries) != 3 {
		t.Errorf("expected 3 entries, got %d", len(entries))
	}

	c.Remove("a")
	_, ok = c.Get("a")
	if ok {
		t.Errorf("expected 'a' to be removed")
	}
}

func TestBudget(t *testing.T) {
	storagePath := filepath.Join(os.TempDir(), "jarvis_test_budget")
	defer os.RemoveAll(storagePath)

	emb := NewLocalEmbedding(16)
	mem, err := New(storagePath, emb)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer mem.Close()

	mem.Store(Record{Source: "test", Type: "a", Summary: "record a"})
	mem.Store(Record{Source: "test", Type: "b", Summary: "record b"})

	budget := mem.Budget()
	if budget["t1"] <= 0 {
		t.Errorf("expected t1 > 0, got %d", budget["t1"])
	}
	if budget["t2"] <= 0 {
		t.Errorf("expected t2 > 0, got %d", budget["t2"])
	}
	if _, ok := budget["t4"]; !ok {
		t.Error("expected t4 in budget")
	}
	if _, ok := budget["t5"]; !ok {
		t.Error("expected t5 in budget")
	}
	if _, ok := budget["hnsw"]; !ok {
		t.Error("expected hnsw in budget")
	}
}

func TestBackgroundPrefetch(t *testing.T) {
	storagePath := filepath.Join(os.TempDir(), "jarvis_test_prefetch")
	defer os.RemoveAll(storagePath)

	emb := NewLocalEmbedding(16)
	mem, err := New(storagePath, emb)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer mem.Close()

	mem.Store(Record{Source: "test", Type: "match", Summary: "hello world greeting"})
	mem.Store(Record{Source: "test", Type: "other", Summary: "goodbye world farewell"})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mem.StartBackgroundPrefetch(ctx)

	time.Sleep(200 * time.Millisecond)
}
