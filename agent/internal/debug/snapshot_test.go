package debug

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Deepakraj889/jarvis/agent/internal/evolution"
)

func TestNewSnapshotter(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_snapshotter")
	defer os.RemoveAll(path)

	pool := evolution.NewPool(100)
	s := NewSnapshotter(pool, path)
	if s == nil {
		t.Fatal("expected Snapshotter")
	}
}

func TestSnapshotterTakeSnapshot(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_snapshot_take")
	defer os.RemoveAll(path)

	pool := evolution.NewPool(100)
	s := NewSnapshotter(pool, path)

	snapshot := s.TakeSnapshot()
	if snapshot.Timestamp.IsZero() {
		t.Error("expected non-zero timestamp")
	}
	if snapshot.GeneCount <= 0 {
		t.Errorf("expected positive gene count, got %d", snapshot.GeneCount)
	}
}

func TestSnapshotterMultipleSnapshots(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_snapshot_multi")
	defer os.RemoveAll(path)

	pool := evolution.NewPool(100)
	s := NewSnapshotter(pool, path)

	s.TakeSnapshot()
	s.TakeSnapshot()
	s.TakeSnapshot()

	snapshots := s.Snapshots()
	if len(snapshots) != 3 {
		t.Errorf("expected 3 snapshots, got %d", len(snapshots))
	}
}

func TestSnapshotterSaveLoad(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_snapshot_saveload")
	defer os.RemoveAll(path)

	pool := evolution.NewPool(100)
	s1 := NewSnapshotter(pool, path)
	s1.TakeSnapshot()
	s1.Save()

	s2 := NewSnapshotter(pool, path)
	s2.Load()

	snapshots := s2.Snapshots()
	if len(snapshots) != 1 {
		t.Errorf("expected 1 snapshot after load, got %d", len(snapshots))
	}
}

func TestSnapshotterNicheBreakdown(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_snapshot_niche")
	defer os.RemoveAll(path)

	pool := evolution.NewPool(100)
	s := NewSnapshotter(pool, path)

	snapshot := s.TakeSnapshot()
	if len(snapshot.NicheBreakdown) == 0 {
		t.Error("expected non-empty niche breakdown")
	}
}

func TestSnapshotterTopGenes(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_snapshot_top")
	defer os.RemoveAll(path)

	pool := evolution.NewPool(100)
	s := NewSnapshotter(pool, path)

	snapshot := s.TakeSnapshot()
	if len(snapshot.TopGenes) == 0 {
		t.Error("expected at least one top gene")
	}
	for _, g := range snapshot.TopGenes {
		if g.Kind == "" {
			t.Error("expected non-empty kind for top gene")
		}
	}
}

func TestSnapshotterEmptyPool(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_snapshot_empty")
	defer os.RemoveAll(path)

	pool := evolution.NewPool(1)
	s := NewSnapshotter(pool, path)

	snapshot := s.TakeSnapshot()
	if snapshot.AvgFitness != 0 {
		t.Logf("avg fitness: %f", snapshot.AvgFitness)
	}
}
