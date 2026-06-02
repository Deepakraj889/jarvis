package debug

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type AuditEntry struct {
	Index     int       `json:"index"`
	Hash      string    `json:"hash"`
	PrevHash  string    `json:"prev_hash"`
	Data      string    `json:"data"`
	Timestamp time.Time `json:"timestamp"`
}

type Auditor struct {
	mu       sync.Mutex
	path     string
	entries  []AuditEntry
	stopCh   chan struct{}
	wg       sync.WaitGroup
	interval time.Duration
}

func NewAuditor(storagePath string, interval time.Duration) *Auditor {
	a := &Auditor{
		path:     filepath.Join(storagePath, "auditor"),
		stopCh:   make(chan struct{}),
		interval: interval,
	}
	os.MkdirAll(a.path, 0700)
	a.load()
	return a
}

func (a *Auditor) Start() {
	a.wg.Add(1)
	go a.run()
}

func (a *Auditor) Stop() {
	close(a.stopCh)
	a.wg.Wait()
}

func (a *Auditor) Append(data string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	prevHash := ""
	if len(a.entries) > 0 {
		prevHash = a.entries[len(a.entries)-1].Hash
	}

	entry := AuditEntry{
		Index:     len(a.entries),
		Hash:      hashEntry(data, prevHash),
		PrevHash:  prevHash,
		Data:      data,
		Timestamp: time.Now(),
	}

	a.entries = append(a.entries, entry)
	a.appendToFile(entry)
}

func (a *Auditor) Verify() []int {
	a.mu.Lock()
	defer a.mu.Unlock()

	var broken []int
	for i, entry := range a.entries {
		expectedHash := hashEntry(entry.Data, entry.PrevHash)
		if expectedHash != entry.Hash {
			broken = append(broken, i)
		}
		if i > 0 {
			if entry.PrevHash != a.entries[i-1].Hash {
				broken = append(broken, i)
			}
		}
	}
	return broken
}

func (a *Auditor) IntegrityReport() string {
	a.mu.Lock()
	defer a.mu.Unlock()

	broken := a.verifyLocked()
	report := fmt.Sprintf("Auditor Report (%s)\n", time.Now().Format(time.RFC3339))
	report += fmt.Sprintf("  Entries: %d\n", len(a.entries))
	report += fmt.Sprintf("  Integrity: ")

	if len(broken) == 0 {
		report += "PASS\n"
	} else {
		report += fmt.Sprintf("FAIL (%d broken links)\n", len(broken))
		for _, idx := range broken {
			report += fmt.Sprintf("    Entry %d: hash mismatch\n", idx)
		}
	}
	return report
}

func (a *Auditor) verifyLocked() []int {
	var broken []int
	for i, entry := range a.entries {
		expected := hashEntry(entry.Data, entry.PrevHash)
		if expected != entry.Hash {
			broken = append(broken, i)
		}
		if i > 0 && entry.PrevHash != a.entries[i-1].Hash {
			broken = append(broken, i)
		}
	}
	return broken
}

func (a *Auditor) load() {
	path := filepath.Join(a.path, "audit.jsonl")
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	lines := splitAuditLines(string(data))
	for _, line := range lines {
		line = auditTrim(line)
		if line == "" {
			continue
		}
		var entry AuditEntry
		if json.Unmarshal([]byte(line), &entry) == nil {
			a.entries = append(a.entries, entry)
		}
	}
}

func (a *Auditor) appendToFile(entry AuditEntry) {
	path := filepath.Join(a.path, "audit.jsonl")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	data, _ := json.Marshal(entry)
	f.Write(data)
	f.WriteString("\n")
}

func (a *Auditor) run() {
	defer a.wg.Done()
	ticker := time.NewTicker(a.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			broken := a.Verify()
			if len(broken) > 0 {
				log.Printf("[auditor] WARNING: integrity check failed at entries %v", broken)
			}
		case <-a.stopCh:
			return
		}
	}
}

func hashEntry(data, prevHash string) string {
	h := sha256.New()
	h.Write([]byte(data))
	h.Write([]byte(prevHash))
	return hex.EncodeToString(h.Sum(nil))
}

func splitAuditLines(s string) []string {
	var lines []string
	current := ""
	for _, ch := range s {
		if ch == '\n' {
			lines = append(lines, current)
			current = ""
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func auditTrim(s string) string {
	start := 0
	end := len(s) - 1
	for start <= end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\r') {
		start++
	}
	for end >= start && (s[end] == ' ' || s[end] == '\t' || s[end] == '\r') {
		end--
	}
	if start > end {
		return ""
	}
	return s[start : end+1]
}
