package memory

import (
	"container/ring"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/eventbus"
)

const (
	t1Capacity = 500
)

type Record struct {
	ID        eventbus.EventID `json:"id"`
	Source    string           `json:"source"`
	Type      string           `json:"type"`
	Priority  int              `json:"priority"`
	Timestamp time.Time        `json:"timestamp"`
	Summary   string           `json:"summary"`
}

type Query struct {
	Source string    `json:"source,omitempty"`
	Type   string    `json:"type,omitempty"`
	Since  time.Time `json:"since,omitempty"`
	Limit  int       `json:"limit,omitempty"`
	Text   string    `json:"text,omitempty"`
}

type Interface interface {
	Store(rec Record) error
	Query(q Query) ([]Record, error)
	Recent(limit int) ([]Record, error)
	Close() error
}

type Memory struct {
	t1   *T1Memory
	t2   *T2Memory
	hnsw *HNSWIndex
}

func New(storagePath string) (*Memory, error) {
	t2Path := filepath.Join(storagePath, "memory.db")

	t1 := NewT1Memory()
	t2, err := NewT2Memory(t2Path)
	if err != nil {
		return nil, fmt.Errorf("init T2 memory: %w", err)
	}

	hnsw := NewHNSWIndex(100)

	return &Memory{
		t1:   t1,
		t2:   t2,
		hnsw: hnsw,
	}, nil
}

func (m *Memory) Store(rec Record) error {
	m.t1.Store(rec)
	if err := m.t2.Store(rec); err != nil {
		return err
	}
	m.hnsw.Insert(rec)
	return nil
}

func (m *Memory) Query(q Query) ([]Record, error) {
	if q.Limit <= 0 {
		q.Limit = 10
	}

	t2Results, err := m.t2.Query(q)
	if err != nil {
		return nil, err
	}

	if len(t2Results) > 0 {
		return t2Results, nil
	}

	recent := m.t1.Query(q)
	return recent, nil
}

func (m *Memory) Recent(limit int) ([]Record, error) {
	return m.t1.Recent(limit), nil
}

func (m *Memory) Close() error {
	return m.t2.Close()
}

func (m *Memory) T1() *T1Memory    { return m.t1 }
func (m *Memory) T2() *T2Memory    { return m.t2 }
func (m *Memory) HNSW() *HNSWIndex { return m.hnsw }

type T1Memory struct {
	mu   sync.RWMutex
	ring *ring.Ring
}

func NewT1Memory() *T1Memory {
	return &T1Memory{
		ring: ring.New(t1Capacity),
	}
}

func (m *T1Memory) Store(rec Record) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ring.Value = rec
	m.ring = m.ring.Next()
}

func (m *T1Memory) Query(q Query) []Record {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []Record
	m.ring.Do(func(v interface{}) {
		if v == nil {
			return
		}
		rec := v.(Record)
		if !matchesQuery(rec, q) {
			return
		}
		results = append(results, rec)
	})

	if q.Limit > 0 && len(results) > q.Limit {
		results = results[:q.Limit]
	}
	return results
}

func (m *T1Memory) Recent(limit int) []Record {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []Record
	m.ring.Do(func(v interface{}) {
		if v == nil {
			return
		}
		results = append(results, v.(Record))
	})

	if len(results) > limit {
		results = results[:limit]
	}
	return results
}

type T2Memory struct {
	mu      sync.RWMutex
	path    string
	records []Record
}

func NewT2Memory(path string) (*T2Memory, error) {
	m := &T2Memory{path: path}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			m.records = make([]Record, 0, 1000)
			return m, nil
		}
		return nil, err
	}

	if len(data) > 0 {
		if err := json.Unmarshal(data, &m.records); err != nil {
			m.records = make([]Record, 0, 1000)
			return m, nil
		}
	} else {
		m.records = make([]Record, 0, 1000)
	}

	return m, nil
}

func (m *T2Memory) Store(rec Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.records = append(m.records, rec)

	if len(m.records)%100 == 0 {
		return m.save()
	}
	return nil
}

func (m *T2Memory) Query(q Query) ([]Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []Record
	for _, rec := range m.records {
		if !matchesQuery(rec, q) {
			continue
		}
		results = append(results, rec)
		if q.Limit > 0 && len(results) >= q.Limit {
			break
		}
	}
	return results, nil
}

func (m *T2Memory) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.save()
}

func (m *T2Memory) save() error {
	data, err := json.Marshal(m.records)
	if err != nil {
		return err
	}
	os.MkdirAll(filepath.Dir(m.path), 0700)
	return os.WriteFile(m.path, data, 0600)
}

func matchesQuery(rec Record, q Query) bool {
	if q.Source != "" && rec.Source != q.Source {
		return false
	}
	if q.Type != "" && rec.Type != q.Type {
		return false
	}
	if !q.Since.IsZero() && rec.Timestamp.Before(q.Since) {
		return false
	}
	return true
}
