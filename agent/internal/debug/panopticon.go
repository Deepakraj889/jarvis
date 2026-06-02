package debug

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type EventRecord struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Source    string    `json:"source"`
	Detail    string    `json:"detail"`
	Timestamp time.Time `json:"timestamp"`
	TraceID   uint64    `json:"trace_id"`
	ParentID  string    `json:"parent_id,omitempty"`
}

type AuditorReport struct {
	Healthy   bool      `json:"healthy"`
	Issues    []string  `json:"issues"`
	Warnings  []string  `json:"warnings"`
	LastAudit time.Time `json:"last_audit"`
}

type Panopticon struct {
	mu          sync.RWMutex
	events      []EventRecord
	maxEvents   int
	storagePath string
	traceID     uint64
}

func NewPanopticon(storagePath string) *Panopticon {
	p := &Panopticon{
		events:      make([]EventRecord, 0, 10000),
		maxEvents:   10000,
		storagePath: filepath.Join(storagePath, "panopticon"),
	}
	p.load()
	return p
}

func (p *Panopticon) Record(evt EventRecord) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.traceID++
	if evt.TraceID == 0 {
		evt.TraceID = p.traceID
	}
	if evt.ID == "" {
		evt.ID = fmt.Sprintf("evt-%d", time.Now().UnixNano())
	}
	if evt.Timestamp.IsZero() {
		evt.Timestamp = time.Now()
	}

	p.events = append(p.events, evt)
	if len(p.events) > p.maxEvents {
		p.events = p.events[len(p.events)-p.maxEvents:]
	}

	if len(p.events)%100 == 0 {
		p.save()
	}
}

func (p *Panopticon) Trace(traceID uint64) []EventRecord {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var chain []EventRecord
	for _, e := range p.events {
		if e.TraceID == traceID {
			chain = append(chain, e)
		}
	}

	sort.Slice(chain, func(i, j int) bool {
		return chain[i].Timestamp.Before(chain[j].Timestamp)
	})
	return chain
}

func (p *Panopticon) Explain(eventID string) string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	for _, e := range p.events {
		if e.ID == eventID {
			return fmt.Sprintf("Event %s: [%s] from %s at %s\nDetail: %s\nTrace: %d",
				e.ID, e.Type, e.Source, e.Timestamp.Format(time.RFC3339), e.Detail, e.TraceID)
		}
	}
	return "event not found"
}

func (p *Panopticon) Snapshot() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	typeCount := make(map[string]int)
	sourceCount := make(map[string]int)
	for _, e := range p.events {
		typeCount[e.Type]++
		sourceCount[e.Source]++
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Panopticon Snapshot (%s)\n", time.Now().Format(time.RFC3339)))
	sb.WriteString(fmt.Sprintf("Total events: %d\n", len(p.events)))
	sb.WriteString(fmt.Sprintf("Max events: %d\n", p.maxEvents))
	sb.WriteString("\nEvents by type:\n")
	for t, c := range typeCount {
		sb.WriteString(fmt.Sprintf("  %s: %d\n", t, c))
	}
	sb.WriteString("\nEvents by source:\n")
	for s, c := range sourceCount {
		sb.WriteString(fmt.Sprintf("  %s: %d\n", s, c))
	}
	return sb.String()
}

func (p *Panopticon) Health() AuditorReport {
	p.mu.RLock()
	defer p.mu.RUnlock()

	report := AuditorReport{
		Healthy:   true,
		LastAudit: time.Now(),
	}

	if len(p.events) == 0 {
		report.Warnings = append(report.Warnings, "no events recorded")
		return report
	}

	threshold := time.Now().Add(-5 * time.Minute)
	recentCount := 0
	for _, e := range p.events {
		if e.Timestamp.After(threshold) {
			recentCount++
		}
	}

	if recentCount > 100 {
		report.Warnings = append(report.Warnings, fmt.Sprintf("high event rate: %d in last 5min", recentCount))
	}

	if len(p.events) > p.maxEvents*90/100 {
		report.Warnings = append(report.Warnings, "event buffer near capacity")
	}

	return report
}

func (p *Panopticon) DriftReport() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if len(p.events) < 10 {
		return "insufficient data for drift analysis"
	}

	threshold := time.Now().Add(-24 * time.Hour)
	recent := 0
	old := 0

	for _, e := range p.events {
		if e.Timestamp.After(threshold) {
			recent++
		} else {
			old++
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Drift Report (%s)\n", time.Now().Format(time.RFC3339)))
	sb.WriteString(fmt.Sprintf("  Events in last 24h: %d\n", recent))
	sb.WriteString(fmt.Sprintf("  Events older: %d\n", old))
	sb.WriteString(fmt.Sprintf("  Total: %d\n", len(p.events)))

	typeCount := make(map[string]int)
	for _, e := range p.events {
		typeCount[e.Type]++
	}

	sb.WriteString("\n  Event type distribution:\n")
	for t, c := range typeCount {
		pct := float64(c) / float64(len(p.events)) * 100
		sb.WriteString(fmt.Sprintf("    %s: %d (%.1f%%)\n", t, c, pct))
	}

	return sb.String()
}

func (p *Panopticon) QueryBySource(source string, limit int) []EventRecord {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var result []EventRecord
	for i := len(p.events) - 1; i >= 0 && len(result) < limit; i-- {
		if p.events[i].Source == source {
			result = append(result, p.events[i])
		}
	}
	return result
}

func (p *Panopticon) load() {
	path := filepath.Join(p.storagePath, "events.jsonl")
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var evt EventRecord
		if json.Unmarshal([]byte(line), &evt) == nil {
			p.events = append(p.events, evt)
		}
	}
}

func (p *Panopticon) save() {
	os.MkdirAll(p.storagePath, 0700)
	path := filepath.Join(p.storagePath, "events.jsonl")

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()

	for _, e := range p.events {
		if data, err := json.Marshal(e); err == nil {
			f.Write(data)
			f.WriteString("\n")
		}
	}
}

func (p *Panopticon) Close() {
	p.save()
}
