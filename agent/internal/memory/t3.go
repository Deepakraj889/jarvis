package memory

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type t3Archive struct {
	Records  []Record  `json:"records"`
	Archived time.Time `json:"archived"`
}

func (m *Memory) ArchiveTier3() (int, error) {
	cutoff := time.Now().Add(-7 * 24 * time.Hour)

	var oldRecords []Record
	m.t2.mu.RLock()
	for _, rec := range m.t2.records {
		if rec.Timestamp.Before(cutoff) {
			oldRecords = append(oldRecords, rec)
		}
	}
	m.t2.mu.RUnlock()

	if len(oldRecords) == 0 {
		return 0, nil
	}

	archives := make(map[string][]Record)
	for _, rec := range oldRecords {
		dateKey := rec.Timestamp.Format("2006-01")
		archives[dateKey] = append(archives[dateKey], rec)
	}

	count := 0
	for dateKey, recs := range archives {
		archivePath := filepath.Join(m.t2.path + "." + dateKey + ".archive")
		arch := t3Archive{
			Records:  recs,
			Archived: time.Now(),
		}
		data, err := json.Marshal(arch)
		if err != nil {
			return count, fmt.Errorf("marshal archive %s: %w", dateKey, err)
		}

		var buf []byte
		pr, pw, err := os.Pipe()
		if err != nil {
			return count, fmt.Errorf("pipe: %w", err)
		}

		go func() {
			gw := gzip.NewWriter(pw)
			gw.Write(data)
			gw.Close()
			pw.Close()
		}()

		buf = make([]byte, 0, len(data))
		tmp := make([]byte, 4096)
		for {
			n, err := pr.Read(tmp)
			if n > 0 {
				buf = append(buf, tmp[:n]...)
			}
			if err != nil {
				break
			}
		}
		pr.Close()

		os.MkdirAll(filepath.Dir(archivePath), 0700)
		if err := os.WriteFile(archivePath, buf, 0600); err != nil {
			return count, fmt.Errorf("write archive %s: %w", dateKey, err)
		}
		count += len(recs)
	}

	m.t2.mu.Lock()
	var remaining []Record
	for _, rec := range m.t2.records {
		if !rec.Timestamp.Before(cutoff) {
			remaining = append(remaining, rec)
		}
	}
	m.t2.records = remaining
	m.t2.mu.Unlock()

	if err := m.t2.save(); err != nil {
		return count, fmt.Errorf("save t2 after archive: %w", err)
	}

	return count, nil
}

func (m *Memory) QueryTier3(q Query) ([]Record, error) {
	pattern := m.t2.path + ".*.archive"
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("glob archives: %w", err)
	}

	var results []Record
	for _, archivePath := range matches {
		data, err := os.ReadFile(archivePath)
		if err != nil {
			continue
		}

		gr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			continue
		}

		var decompressed bytes.Buffer
		_, err = decompressed.ReadFrom(gr)
		gr.Close()
		if err != nil {
			continue
		}

		var arch t3Archive
		if err := json.Unmarshal(decompressed.Bytes(), &arch); err != nil {
			continue
		}

		for _, rec := range arch.Records {
			if matchesQuery(rec, q) {
				results = append(results, rec)
				if q.Limit > 0 && len(results) >= q.Limit {
					return results, nil
				}
			}
		}
	}

	if q.Limit > 0 && len(results) > q.Limit {
		results = results[:q.Limit]
	}
	return results, nil
}
