package security

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type VaultEntry struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Detail    string    `json:"detail"`
	DataClass string    `json:"data_class,omitempty"`
	Size      int       `json:"size,omitempty"`
	Endpoint  string    `json:"endpoint,omitempty"`
	Success   bool      `json:"success"`
}

type Vault struct {
	mu      sync.Mutex
	entries []VaultEntry
	path    string
}

func NewVault(storagePath string) *Vault {
	v := &Vault{
		entries: make([]VaultEntry, 0, 1000),
		path:    filepath.Join(storagePath, "vault.jsonl"),
	}
	v.load()
	return v
}

func (v *Vault) Log(entry VaultEntry) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if entry.ID == "" {
		entry.ID = fmt.Sprintf("v-%d", time.Now().UnixNano())
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}

	v.entries = append(v.entries, entry)
	v.append(entry)
}

func (v *Vault) LogCloudSend(dataClass string, size int, endpoint string) {
	v.Log(VaultEntry{
		Type:      "cloud_send",
		DataClass: dataClass,
		Size:      size,
		Endpoint:  endpoint,
		Success:   true,
	})
}

func (v *Vault) LogBlock(dataClass string, detail string) {
	v.Log(VaultEntry{
		Type:      "block",
		DataClass: dataClass,
		Detail:    detail,
		Success:   false,
	})
}

func (v *Vault) LogRedaction(dataClass string) {
	v.Log(VaultEntry{
		Type:      "redaction",
		DataClass: dataClass,
		Success:   true,
	})
}

func (v *Vault) LogOverride(dataClass string) {
	v.Log(VaultEntry{
		Type:      "override",
		DataClass: dataClass,
		Success:   true,
	})
}

func (v *Vault) LogBackup(success bool, size int) {
	v.Log(VaultEntry{
		Type:    "backup",
		Detail:  "Google Drive backup",
		Size:    size,
		Success: success,
	})
}

func (v *Vault) Query(entryType string, limit int) []VaultEntry {
	v.mu.Lock()
	defer v.mu.Unlock()

	var result []VaultEntry
	for i := len(v.entries) - 1; i >= 0 && len(result) < limit; i-- {
		if entryType == "" || v.entries[i].Type == entryType {
			result = append(result, v.entries[i])
		}
	}
	return result
}

func (v *Vault) Count() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return len(v.entries)
}

func (v *Vault) Summary() string {
	v.mu.Lock()
	defer v.mu.Unlock()

	var cloudSends, blocks, redactions, overrides, backups int
	var backupSuccesses int

	for _, e := range v.entries {
		switch e.Type {
		case "cloud_send":
			cloudSends++
		case "block":
			blocks++
		case "redaction":
			redactions++
		case "override":
			overrides++
		case "backup":
			backups++
			if e.Success {
				backupSuccesses++
			}
		}
	}

	return fmt.Sprintf("Vault Summary:\n  Cloud sends: %d\n  Blocks: %d\n  Redactions: %d\n  Overrides: %d\n  Backups: %d (%d successful)",
		cloudSends, blocks, redactions, overrides, backups, backupSuccesses)
}

func (v *Vault) load() {
	data, err := os.ReadFile(v.path)
	if err != nil {
		return
	}

	lines := splitLines(string(data))
	for _, line := range lines {
		line = stringsTrimSpace(line)
		if line == "" {
			continue
		}
		var entry VaultEntry
		if json.Unmarshal([]byte(line), &entry) == nil {
			v.entries = append(v.entries, entry)
		}
	}
}

func (v *Vault) append(entry VaultEntry) {
	data, _ := json.Marshal(entry)
	os.MkdirAll(filepath.Dir(v.path), 0700)

	f, err := os.OpenFile(v.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()

	f.Write(data)
	f.WriteString("\n")
}

func splitLines(s string) []string {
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

func stringsTrimSpace(s string) string {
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
