package test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewImmuneMemory(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_immem")
	defer os.RemoveAll(path)

	im := NewImmuneMemory(path)
	if im == nil {
		t.Fatal("expected ImmuneMemory")
	}
}

func TestImmuneMemoryRecord(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_immem_record")
	defer os.RemoveAll(path)

	im := NewImmuneMemory(path)
	im.Record("sig1", "failure 1", "resolution 1")
	if im.Count() != 1 {
		t.Errorf("expected 1 entry, got %d", im.Count())
	}
}

func TestImmuneMemoryRecordDuplicate(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_immem_dup")
	defer os.RemoveAll(path)

	im := NewImmuneMemory(path)
	im.Record("sig1", "failure 1", "resolution 1")
	im.Record("sig1", "failure 1", "resolution 2")

	entry := im.Recognize("sig1")
	if entry == nil {
		t.Fatal("expected to recognize sig1")
	}
	if entry.Count != 2 {
		t.Errorf("expected count 2, got %d", entry.Count)
	}
}

func TestImmuneMemoryRecognize(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_immem_recog")
	defer os.RemoveAll(path)

	im := NewImmuneMemory(path)
	im.Record("known_sig", "something broke", "fixed it")

	entry := im.Recognize("known_sig")
	if entry == nil {
		t.Fatal("expected to recognize known signature")
	}
	if entry.Failure != "something broke" {
		t.Errorf("expected 'something broke', got %q", entry.Failure)
	}
}

func TestImmuneMemoryRecognizeUnknown(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_immem_unknown")
	defer os.RemoveAll(path)

	im := NewImmuneMemory(path)
	entry := im.Recognize("unknown_sig")
	if entry != nil {
		t.Error("expected nil for unknown signature")
	}
}

func TestImmuneMemoryGetFrequent(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_immem_freq")
	defer os.RemoveAll(path)

	im := NewImmuneMemory(path)
	im.Record("common_sig", "frequent failure", "fix")
	im.Record("common_sig", "frequent failure", "fix")
	im.Record("common_sig", "frequent failure", "fix")
	im.Record("rare_sig", "one time", "fix")

	frequent := im.GetFrequent(3)
	if len(frequent) != 1 {
		t.Errorf("expected 1 frequent entry, got %d", len(frequent))
	}
	if len(frequent) > 0 && frequent[0].Signature != "common_sig" {
		t.Errorf("expected common_sig, got %s", frequent[0].Signature)
	}
}

func TestImmuneMemoryPersists(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_immem_persist")
	defer os.RemoveAll(path)

	im1 := NewImmuneMemory(path)
	im1.Record("persistent_sig", "persistent failure", "persistent fix")

	im2 := NewImmuneMemory(path)
	if im2.Count() != 1 {
		t.Errorf("expected 1 entry after reload, got %d", im2.Count())
	}
}

func TestImmuneMemoryEmpty(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_immem_empty")
	defer os.RemoveAll(path)

	im := NewImmuneMemory(path)
	if im.Count() != 0 {
		t.Errorf("expected 0 entries in empty memory, got %d", im.Count())
	}
}
