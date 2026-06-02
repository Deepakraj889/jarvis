package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewStateTree(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_statetree")
	defer os.RemoveAll(path)

	st := NewStateTree(path, []byte("test-key-32-bytes-long!"))
	if st == nil {
		t.Fatal("expected StateTree")
	}
	if st.DeltaCount() != 0 {
		t.Errorf("expected 0 deltas, got %d", st.DeltaCount())
	}
}

func TestStateTreeAppendDelta(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_statetree_delta")
	defer os.RemoveAll(path)

	st := NewStateTree(path, []byte("test-key-32-bytes-long!"))
	err := st.AppendDelta([]byte("first delta"))
	if err != nil {
		t.Fatalf("AppendDelta: %v", err)
	}
	if st.DeltaCount() != 1 {
		t.Errorf("expected 1 delta, got %d", st.DeltaCount())
	}
}

func TestStateTreeAppendMultipleDeltas(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_statetree_multi")
	defer os.RemoveAll(path)

	st := NewStateTree(path, []byte("test-key-32-bytes-long!"))
	st.AppendDelta([]byte("delta 1"))
	st.AppendDelta([]byte("delta 2"))
	st.AppendDelta([]byte("delta 3"))

	if st.DeltaCount() != 3 {
		t.Errorf("expected 3 deltas, got %d", st.DeltaCount())
	}
}

func TestStateTreeCreateSnapshot(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_statetree_snap")
	defer os.RemoveAll(path)

	st := NewStateTree(path, []byte("test-key-32-bytes-long!"))
	manifest, err := st.CreateSnapshot([]byte("full snapshot"))
	if err != nil {
		t.Fatalf("CreateSnapshot: %v", err)
	}
	if manifest == nil {
		t.Fatal("expected manifest")
	}
	if manifest.ID == "" {
		t.Error("expected non-empty ID")
	}
}

func TestStateTreeRestore(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_statetree_restore")
	defer os.RemoveAll(path)

	st := NewStateTree(path, []byte("test-key-32-bytes-long!"))
	st.CreateSnapshot([]byte("base state"))
	st.AppendDelta([]byte("delta 1"))
	st.AppendDelta([]byte("delta 2"))

	data, err := st.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty restored data")
	}
}

func TestStateTreeRestoreNoSnapshot(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_statetree_nosnap")
	defer os.RemoveAll(path)

	st := NewStateTree(path, []byte("test-key-32-bytes-long!"))
	_, err := st.Restore()
	if err == nil {
		t.Error("expected error when no snapshot exists")
	}
}

func TestStateTreeIntegrityCheck(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_statetree_integrity")
	defer os.RemoveAll(path)

	st := NewStateTree(path, []byte("test-key-32-bytes-long!"))
	st.AppendDelta([]byte("delta to verify"))

	ok, err := st.IntegrityCheck()
	if err != nil {
		t.Fatalf("IntegrityCheck: %v", err)
	}
	if !ok {
		t.Error("expected integrity check to pass")
	}
}

func TestStateTreeSnapshotResetsDeltas(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_statetree_reset")
	defer os.RemoveAll(path)

	st := NewStateTree(path, []byte("test-key-32-bytes-long!"))
	st.AppendDelta([]byte("old delta"))
	st.CreateSnapshot([]byte("new snapshot"))

	count := st.DeltaCount()
	if count != 0 {
		t.Errorf("expected 0 deltas after snapshot, got %d", count)
	}
}

func TestStateTreePersists(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_statetree_persist")
	defer os.RemoveAll(path)

	st1 := NewStateTree(path, []byte("test-key-32-bytes-long!"))
	st1.AppendDelta([]byte("persistent delta"))

	st2 := NewStateTree(path, []byte("test-key-32-bytes-long!"))
	if st2.DeltaCount() != 1 {
		t.Errorf("expected 1 delta after reload, got %d", st2.DeltaCount())
	}
}
