package backup

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func tempPath(t *testing.T) string {
	return filepath.Join(os.TempDir(), "jarvis_test_backup")
}

func TestNewEngine(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	e := NewEngine(path, []byte("test-key-32-bytes-long!"))
	if e == nil {
		t.Fatal("expected engine")
	}
}

func TestCreateAndRestoreBackup(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	e := NewEngine(path, []byte("test-key-32-bytes-long!"))
	data := []byte("test backup data")

	manifest, err := e.CreateBackup("gene_pool", data)
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}

	if manifest.ID == "" {
		t.Error("expected non-empty ID")
	}
	if manifest.SizeBytes <= 0 {
		t.Errorf("expected positive size, got %d", manifest.SizeBytes)
	}

	restored, err := e.RestoreLatest("gene_pool")
	if err != nil {
		t.Fatalf("RestoreLatest: %v", err)
	}

	if string(restored) != string(data) {
		t.Errorf("expected restored data to match original, got %q", string(restored))
	}
}

func TestRestoreByID(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	e := NewEngine(path, []byte("test-key-32-bytes-long!"))
	manifest, _ := e.CreateBackup("test", []byte("data"))

	restored, err := e.RestoreByID(manifest.ID)
	if err != nil {
		t.Fatalf("RestoreByID: %v", err)
	}
	if string(restored) != "data" {
		t.Errorf("expected 'data', got %q", string(restored))
	}
}

func TestListBackups(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	e := NewEngine(path, []byte("test-key-32-bytes-long!"))
	e.CreateBackup("gene_pool", []byte("gp1"))
	e.CreateBackup("gene_pool", []byte("gp2"))
	e.CreateBackup("config", []byte("cfg"))

	backups := e.ListBackups("gene_pool")
	if len(backups) != 2 {
		t.Errorf("expected 2 gene_pool backups, got %d", len(backups))
	}

	all := e.ListBackups("")
	if len(all) != 3 {
		t.Errorf("expected 3 total backups, got %d", len(all))
	}
}

func TestVerifyIntegrity(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	e := NewEngine(path, []byte("test-key-32-bytes-long!"))
	manifest, _ := e.CreateBackup("test", []byte("verify me"))

	if !e.VerifyIntegrity(manifest.ID) {
		t.Error("expected integrity check to pass")
	}
}

func TestVerifyLatestIntegrity(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	e := NewEngine(path, []byte("test-key-32-bytes-long!"))
	e.CreateBackup("test", []byte("latest"))

	if !e.VerifyLatestIntegrity() {
		t.Error("expected latest integrity check to pass")
	}
}

func TestPurgeOlderThan(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	e := NewEngine(path, []byte("test-key-32-bytes-long!"))
	e.CreateBackup("test", []byte("old"))

	purged := e.PurgeOlderThan(-1 * time.Hour)
	if purged == 0 {
		t.Log("backup was just created, nothing purged")
	}
}

func TestEncryptionRoundTrip(t *testing.T) {
	e := NewEngine(tempPath(t), []byte("test-key-32-bytes-long!"))
	original := []byte("sensitive data")

	encrypted, err := e.encrypt(original)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	decrypted, err := e.decrypt(encrypted)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}

	if string(decrypted) != string(original) {
		t.Errorf("expected original data after decrypt, got %q", string(decrypted))
	}
}

func TestSnapshotBackup(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	e := NewEngine(path, []byte("test-key-32-bytes-long!"))
	manifest, err := e.CreateSnapshot("full", []byte("snapshot data"))
	if err != nil {
		t.Fatalf("CreateSnapshot: %v", err)
	}

	if manifest.Type != "snapshot_full" {
		t.Errorf("expected snapshot_full type, got %s", manifest.Type)
	}
}

func TestDeltaBackup(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	e := NewEngine(path, []byte("test-key-32-bytes-long!"))
	manifest, err := e.CreateDelta("gene_pool", []byte("delta data"))
	if err != nil {
		t.Fatalf("CreateDelta: %v", err)
	}

	if manifest.Type != "delta_gene_pool" {
		t.Errorf("expected delta_gene_pool type, got %s", manifest.Type)
	}
}

func TestNotFoundRestore(t *testing.T) {
	path := tempPath(t)
	defer os.RemoveAll(path)

	e := NewEngine(path, []byte("test-key-32-bytes-long!"))
	_, err := e.RestoreLatest("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent backup type")
	}
}
