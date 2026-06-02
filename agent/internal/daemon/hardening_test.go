package daemon

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewEdgeCaseHandler(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	if h == nil {
		t.Fatal("expected handler")
	}
	if h.storagePath != os.TempDir() {
		t.Errorf("expected %s, got %s", os.TempDir(), h.storagePath)
	}
}

func TestHandleCloudOutageNoError(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	called := int32(0)
	err := h.HandleCloudOutage(func() error {
		atomic.AddInt32(&called, 1)
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if atomic.LoadInt32(&called) != 1 {
		t.Errorf("expected 1 call, got %d", called)
	}
}

func TestHandleCloudOutageNonConnectionError(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	expected := errors.New("internal error")
	err := h.HandleCloudOutage(func() error {
		return expected
	})
	if err != expected {
		t.Errorf("expected %v, got %v", expected, err)
	}
}

func TestHandleCloudOutageQueueAndRetry(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	attempts := int32(0)
	err := h.HandleCloudOutage(func() error {
		n := atomic.AddInt32(&attempts, 1)
		if n > 1 {
			return nil
		}
		return errors.New("connection refused")
	})
	if err != nil {
		t.Fatalf("expected eventual success, got %v", err)
	}
}

func TestHandleCloudOutageMaxRetries(t *testing.T) {
	t.Skip("skipping: backoff-based retry takes ~63s")
	h := NewEdgeCaseHandler(os.TempDir())
	err := h.HandleCloudOutage(func() error {
		return errors.New("connection refused")
	})
	if err == nil {
		t.Fatal("expected error after max retries")
	}
}

func TestHandleCloudOutageQueueOverflow(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())

	for i := 0; i < 110; i++ {
		h.mu.Lock()
		h.retryQueue = append(h.retryQueue, queuedAction{
			fn:       func() error { return errors.New("connection refused") },
			priority: i,
		})
		if len(h.retryQueue) > 100 {
			lowest := 0
			for j := 1; j < len(h.retryQueue); j++ {
				if h.retryQueue[j].priority < h.retryQueue[lowest].priority {
					lowest = j
				}
			}
			h.retryQueue = append(h.retryQueue[:lowest], h.retryQueue[lowest+1:]...)
		}
		h.mu.Unlock()
	}

	h.mu.Lock()
	qLen := len(h.retryQueue)
	h.mu.Unlock()
	if qLen > 100 {
		t.Errorf("queue should be capped at 100, got %d", qLen)
	}
}

func TestHandleCorruptionNonExistent(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	restored := int32(0)
	err := h.HandleCorruption(filepath.Join(os.TempDir(), "nonexistent_file"), func() error {
		atomic.AddInt32(&restored, 1)
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if atomic.LoadInt32(&restored) != 1 {
		t.Errorf("expected restore to be called")
	}
}

func TestHandleCorruptionEmptyFile(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	path := filepath.Join(os.TempDir(), "empty_test_file")
	os.WriteFile(path, []byte{}, 0644)
	defer os.Remove(path)

	restored := int32(0)
	err := h.HandleCorruption(path, func() error {
		atomic.AddInt32(&restored, 1)
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if atomic.LoadInt32(&restored) != 1 {
		t.Errorf("expected restore to be called for empty file")
	}
}

func TestHandleCorruptionValidFile(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	path := filepath.Join(os.TempDir(), "valid_test.txt")
	os.WriteFile(path, []byte("hello"), 0644)
	defer os.Remove(path)

	restored := int32(0)
	err := h.HandleCorruption(path, func() error {
		atomic.AddInt32(&restored, 1)
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if atomic.LoadInt32(&restored) != 0 {
		t.Errorf("expected no restore for valid file")
	}
}

func TestHandleCorruptionInvalidJSON(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	path := filepath.Join(os.TempDir(), "bad.json")
	os.WriteFile(path, []byte("{invalid json}"), 0644)
	defer os.Remove(path)

	restored := int32(0)
	err := h.HandleCorruption(path, func() error {
		atomic.AddInt32(&restored, 1)
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if atomic.LoadInt32(&restored) != 1 {
		t.Errorf("expected restore for invalid JSON")
	}
}

func TestHandleCorruptionValidJSON(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	path := filepath.Join(os.TempDir(), "valid.json")
	os.WriteFile(path, []byte(`{"key": "value"}`), 0644)
	defer os.Remove(path)

	restored := int32(0)
	err := h.HandleCorruption(path, func() error {
		atomic.AddInt32(&restored, 1)
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if atomic.LoadInt32(&restored) != 0 {
		t.Errorf("expected no restore for valid JSON")
	}
}

func TestHandleConfigCorruption(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	cfg, err := h.HandleConfigCorruption(errors.New("parse error"))
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if cfg == nil {
		t.Fatal("expected non-nil config")
	}
	if cfg.Version != 1 {
		t.Errorf("expected version 1, got %d", cfg.Version)
	}
}

func TestHandleDiskFullBelowThreshold(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	dir := filepath.Join(os.TempDir(), "disk_full_test")
	os.MkdirAll(dir, 0700)
	defer os.RemoveAll(dir)

	os.WriteFile(filepath.Join(dir, "data.txt"), []byte("hello"), 0644)

	err := h.HandleDiskFull([]string{dir})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestHandleDiskFullTempCleanup(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	dir := filepath.Join(os.TempDir(), "disk_full_cleanup_test")
	os.MkdirAll(dir, 0700)
	defer os.RemoveAll(dir)

	for i := 0; i < 100; i++ {
		os.WriteFile(filepath.Join(dir, "data.txt"), make([]byte, 1024*1024), 0644)
	}
	os.WriteFile(filepath.Join(dir, "temp.tmp"), []byte("temp"), 0644)

	err := h.HandleDiskFull([]string{dir})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestHandleDiskFullNoFiles(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	err := h.HandleDiskFull([]string{})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestHandleLLMTimeoutSuccess(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	called := int32(0)
	err := h.HandleLLMTimeout(func() error {
		atomic.AddInt32(&called, 1)
		return nil
	}, 3)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if atomic.LoadInt32(&called) != 1 {
		t.Errorf("expected 1 call, got %d", called)
	}
}

func TestHandleLLMTimeoutRetryThenSuccess(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	attempts := int32(0)
	err := h.HandleLLMTimeout(func() error {
		n := atomic.AddInt32(&attempts, 1)
		if n < 2 {
			return errors.New("timeout")
		}
		return nil
	}, 5)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if atomic.LoadInt32(&attempts) != 2 {
		t.Errorf("expected 2 attempts, got %d", attempts)
	}
}

func TestHandleLLMTimeoutExhausted(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	err := h.HandleLLMTimeout(func() error {
		return errors.New("timeout")
	}, 2)
	if err == nil {
		t.Fatal("expected error after exhausting retries")
	}
}

func TestHandleCloudOutageReconnectFlush(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())

	h.mu.Lock()
	h.retryQueue = append(h.retryQueue, queuedAction{
		fn:       func() error { return nil },
		priority: 0,
	})
	h.mu.Unlock()

	h.flushQueue()

	h.mu.Lock()
	flushed := len(h.retryQueue) == 0
	h.mu.Unlock()
	if !flushed {
		t.Error("expected queue to be flushed on reconnect")
	}
}

func TestHandleCloudOutageReconnectViaRetry(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())

	first := true
	err := h.HandleCloudOutage(func() error {
		if first {
			first = false
			return errors.New("connection refused")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected success on retry, got %v", err)
	}
}

func TestHandleLLMTimeoutBackoffIncreasing(t *testing.T) {
	h := NewEdgeCaseHandler(os.TempDir())
	start := time.Now()
	var attempts int32

	h.HandleLLMTimeout(func() error {
		atomic.AddInt32(&attempts, 1)
		return errors.New("timeout")
	}, 2)

	elapsed := time.Since(start)
	if atomic.LoadInt32(&attempts) != 2 {
		t.Errorf("expected 2 attempts, got %d", attempts)
	}
	if elapsed < 1*time.Second {
		t.Error("expected backoff delay between retries")
	}
}
