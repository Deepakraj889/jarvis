package backup

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type BackupManifest struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Type      string    `json:"type"`
	SizeBytes int64     `json:"size_bytes"`
	Checksum  string    `json:"checksum"`
	Version   int       `json:"version"`
}

type Engine struct {
	mu            sync.Mutex
	storagePath   string
	encryptionKey []byte
	manifests     []BackupManifest
	drive         *GoogleDrive
	stateTree     *StateTree
}

func NewEngine(storagePath string, encryptionKey []byte) *Engine {
	e := &Engine{
		storagePath:   filepath.Join(storagePath, "backups"),
		encryptionKey: encryptionKey,
		manifests:     make([]BackupManifest, 0, 100),
		drive:         NewGoogleDrive(storagePath),
		stateTree:     NewStateTree(storagePath, encryptionKey),
	}
	e.loadManifests()
	return e
}

func (e *Engine) CreateBackup(backupType string, data []byte) (*BackupManifest, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	backupID := fmt.Sprintf("bkp-%d", time.Now().UnixNano())
	manifest := BackupManifest{
		ID:        backupID,
		CreatedAt: time.Now(),
		Type:      backupType,
		Version:   1,
	}

	encrypted, err := e.encrypt(data)
	if err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}

	backupPath := filepath.Join(e.storagePath, backupID+".enc")
	os.MkdirAll(filepath.Dir(backupPath), 0700)

	if err := os.WriteFile(backupPath, encrypted, 0600); err != nil {
		return nil, fmt.Errorf("write: %w", err)
	}

	checksum := sha256.Sum256(encrypted)
	manifest.Checksum = hex.EncodeToString(checksum[:])
	manifest.SizeBytes = int64(len(encrypted))

	e.manifests = append(e.manifests, manifest)
	e.saveManifests()

	return &manifest, nil
}

func (e *Engine) CreateSnapshot(backupType string, data []byte) (*BackupManifest, error) {
	return e.CreateBackup("snapshot_"+backupType, data)
}

func (e *Engine) CreateDelta(backupType string, data []byte) (*BackupManifest, error) {
	if err := e.stateTree.AppendDelta(data); err != nil {
		return nil, fmt.Errorf("statetree append delta: %w", err)
	}

	manifest, err := e.CreateBackup("delta_"+backupType, data)
	if err != nil {
		return nil, err
	}

	e.tryUploadToDrive(manifest.ID + ".enc")

	return manifest, nil
}

func (e *Engine) tryUploadToDrive(filename string) {
	if err := e.drive.Authenticate(); err != nil {
		return
	}

	backupPath := filepath.Join(e.storagePath, filename)
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return
	}

	e.drive.Upload(filename, data)
}

func (e *Engine) RestoreLatest(backupType string) ([]byte, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	var latest *BackupManifest
	for _, m := range e.manifests {
		if m.Type == backupType || m.Type == "snapshot_"+backupType || m.Type == "delta_"+backupType {
			if latest == nil || m.CreatedAt.After(latest.CreatedAt) {
				latest = &m
			}
		}
	}

	if latest == nil {
		return nil, fmt.Errorf("no backup found for type %q", backupType)
	}

	data, err := e.readBackup(latest)
	if err == nil {
		return data, nil
	}

	if e.drive.Authenticate() == nil {
		files, listErr := e.drive.List()
		if listErr == nil {
			for _, f := range files {
				if f.Name == latest.ID+".enc" {
					driveData, dlErr := e.drive.Download(f.ID)
					if dlErr == nil {
						return e.decrypt(driveData)
					}
				}
			}
		}
	}

	return nil, err
}

func (e *Engine) RestoreByID(id string) ([]byte, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, m := range e.manifests {
		if m.ID == id {
			return e.readBackup(&m)
		}
	}

	return nil, fmt.Errorf("backup %q not found", id)
}

func (e *Engine) ListBackups(backupType string) []BackupManifest {
	e.mu.Lock()
	defer e.mu.Unlock()

	var result []BackupManifest
	for _, m := range e.manifests {
		if backupType == "" || m.Type == backupType || m.Type == "snapshot_"+backupType || m.Type == "delta_"+backupType {
			result = append(result, m)
		}
	}
	return result
}

func (e *Engine) VerifyIntegrity(id string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, m := range e.manifests {
		if m.ID == id {
			backupPath := filepath.Join(e.storagePath, id+".enc")
			data, err := os.ReadFile(backupPath)
			if err != nil {
				return false
			}

			checksum := sha256.Sum256(data)
			return hex.EncodeToString(checksum[:]) == m.Checksum
		}
	}
	return false
}

func (e *Engine) VerifyLatestIntegrity() bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	if len(e.manifests) == 0 {
		return false
	}

	latest := e.manifests[len(e.manifests)-1]
	return e.verifyFile(latest)
}

func (e *Engine) verifyFile(m BackupManifest) bool {
	backupPath := filepath.Join(e.storagePath, m.ID+".enc")
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return false
	}

	checksum := sha256.Sum256(data)
	return hex.EncodeToString(checksum[:]) == m.Checksum
}

func (e *Engine) PurgeOlderThan(d time.Duration) int {
	e.mu.Lock()
	defer e.mu.Unlock()

	cutoff := time.Now().Add(-d)
	var kept []BackupManifest
	purged := 0

	for _, m := range e.manifests {
		if m.CreatedAt.Before(cutoff) {
			backupPath := filepath.Join(e.storagePath, m.ID+".enc")
			os.Remove(backupPath)
			purged++
		} else {
			kept = append(kept, m)
		}
	}

	e.manifests = kept
	e.saveManifests()
	return purged
}

func (e *Engine) encrypt(plaintext []byte) ([]byte, error) {
	key := sha256.Sum256(e.encryptionKey)

	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func (e *Engine) decrypt(ciphertext []byte) ([]byte, error) {
	key := sha256.Sum256(e.encryptionKey)

	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

func (e *Engine) readBackup(m *BackupManifest) ([]byte, error) {
	backupPath := filepath.Join(e.storagePath, m.ID+".enc")
	encrypted, err := os.ReadFile(backupPath)
	if err != nil {
		return nil, err
	}

	return e.decrypt(encrypted)
}

func (e *Engine) loadManifests() {
	manifestPath := filepath.Join(e.storagePath, "manifests.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return
	}

	var all struct {
		Manifests []BackupManifest `json:"manifests"`
	}

	if err := json.Unmarshal(data, &all); err != nil {
		return
	}

	e.manifests = all.Manifests
}

func (e *Engine) saveManifests() {
	os.MkdirAll(e.storagePath, 0700)

	manifestPath := filepath.Join(e.storagePath, "manifests.json")
	data := struct {
		Manifests []BackupManifest `json:"manifests"`
	}{
		Manifests: e.manifests,
	}

	raw, _ := json.MarshalIndent(data, "", "  ")
	os.WriteFile(manifestPath, raw, 0600)
}
