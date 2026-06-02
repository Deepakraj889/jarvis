package daemon

import (
	"encoding/json"
	"errors"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/config"
)

type queuedAction struct {
	fn       func() error
	priority int
}

type EdgeCaseHandler struct {
	mu          sync.Mutex
	storagePath string
	retryQueue  []queuedAction
	cloudDown   bool
}

func NewEdgeCaseHandler(storagePath string) *EdgeCaseHandler {
	return &EdgeCaseHandler{
		storagePath: storagePath,
	}
}

func (h *EdgeCaseHandler) HandleCloudOutage(action func() error) error {
	err := action()
	if err == nil {
		h.mu.Lock()
		h.cloudDown = false
		h.mu.Unlock()
		return nil
	}

	if !isConnectionError(err) {
		return err
	}

	h.mu.Lock()
	h.cloudDown = true
	h.retryQueue = append(h.retryQueue, queuedAction{fn: action, priority: len(h.retryQueue)})
	if len(h.retryQueue) > 100 {
		lowest := 0
		for i := 1; i < len(h.retryQueue); i++ {
			if h.retryQueue[i].priority < h.retryQueue[lowest].priority {
				lowest = i
			}
		}
		h.retryQueue = append(h.retryQueue[:lowest], h.retryQueue[lowest+1:]...)
	}
	h.mu.Unlock()

	backoff := 1 * time.Second
	for attempt := 0; attempt < 6; attempt++ {
		time.Sleep(backoff)
		err := action()
		if err == nil {
			h.mu.Lock()
			h.cloudDown = false
			h.flushQueue()
			h.mu.Unlock()
			return nil
		}
		backoff = time.Duration(math.Min(float64(backoff*2), float64(60*time.Second)))
	}

	return errors.New("cloud outage: max retries exceeded")
}

func (h *EdgeCaseHandler) flushQueue() {
	var remaining []queuedAction
	for _, qa := range h.retryQueue {
		if err := qa.fn(); err != nil {
			remaining = append(remaining, qa)
		}
	}
	h.retryQueue = remaining
}

func (h *EdgeCaseHandler) HandleCorruption(path string, restoreFn func() error) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("file %s does not exist, restoring", path)
			return restoreFn()
		}
		return err
	}

	if info.Size() == 0 {
		log.Printf("file %s is empty, restoring", path)
		return restoreFn()
	}

	if strings.HasSuffix(strings.ToLower(path), ".json") {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !json.Valid(data) {
			log.Printf("file %s has invalid JSON, restoring", path)
			return restoreFn()
		}
	}

	return nil
}

func (h *EdgeCaseHandler) HandleConfigCorruption(err error) (*config.Config, error) {
	log.Printf("config corrupted (%v), falling back to defaults", err)
	cfg := config.Default()
	log.Println("agent operating in degraded mode with default config")
	return cfg, nil
}

func (h *EdgeCaseHandler) HandleDiskFull(storagePaths []string) error {
	type fileInfo struct {
		path string
		size int64
	}
	var allFiles []fileInfo
	totalSize := int64(0)

	for _, sp := range storagePaths {
		filepath.Walk(sp, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if !info.IsDir() {
				allFiles = append(allFiles, fileInfo{path: path, size: info.Size()})
				totalSize += info.Size()
			}
			return nil
		})
	}

	if len(allFiles) == 0 {
		return nil
	}

	const maxStorageMB = 500
	maxBytes := int64(maxStorageMB) * 1024 * 1024
	usedPct := float64(totalSize) / float64(maxBytes) * 100

	if usedPct <= 90 {
		return nil
	}

	removed := int64(0)
	for _, f := range allFiles {
		ext := strings.ToLower(filepath.Ext(f.path))
		if ext == ".tmp" || ext == ".temp" || ext == ".log" || strings.Contains(filepath.Base(f.path), "debug") {
			if err := os.Remove(f.path); err == nil {
				removed += f.size
			}
		}
	}

	totalSize -= removed
	usedPct = float64(totalSize) / float64(maxBytes) * 100

	if usedPct > 95 {
		log.Printf("disk usage critical (%.1f%%), forcing memory eviction", usedPct)
	}

	return nil
}

func (h *EdgeCaseHandler) HandleLLMTimeout(fn func() error, maxRetries int) error {
	backoff := 1 * time.Second
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		err := fn()
		if err == nil {
			return nil
		}
		lastErr = err
		time.Sleep(backoff)
		backoff *= 2
	}

	log.Printf("LLM timeout after %d retries, falling back to NullThinker: %v", maxRetries, lastErr)
	return lastErr
}

func isConnectionError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "no such host") ||
		strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "i/o timeout") ||
		strings.Contains(msg, "eof")
}
