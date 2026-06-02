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

type Delta struct {
	ID        string    `json:"id"`
	ParentID  string    `json:"parent_id"`
	Data      []byte    `json:"data"`
	Timestamp time.Time `json:"timestamp"`
	Checksum  string    `json:"checksum"`
}

type StateTree struct {
	mu           sync.Mutex
	path         string
	deltas       []Delta
	fullSnapshot *BackupManifest
	key          []byte
}

func NewStateTree(path string, encryptionKey []byte) *StateTree {
	st := &StateTree{
		path:   filepath.Join(path, "statetree"),
		key:    encryptionKey,
		deltas: make([]Delta, 0),
	}
	st.load()
	return st
}

func (st *StateTree) AppendDelta(data []byte) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	parentID := ""
	if len(st.deltas) > 0 {
		parentID = st.deltas[len(st.deltas)-1].ID
	}

	checksum := sha256.Sum256(data)
	delta := Delta{
		ID:        fmt.Sprintf("delta-%d", time.Now().UnixNano()),
		ParentID:  parentID,
		Data:      data,
		Timestamp: time.Now(),
		Checksum:  hex.EncodeToString(checksum[:]),
	}

	encrypted, err := st.encryptDelta(delta)
	if err != nil {
		return fmt.Errorf("encrypt delta: %w", err)
	}

	deltaPath := filepath.Join(st.path, delta.ID+".delta")
	os.MkdirAll(filepath.Dir(deltaPath), 0700)
	if err := os.WriteFile(deltaPath, encrypted, 0600); err != nil {
		return fmt.Errorf("write delta: %w", err)
	}

	st.deltas = append(st.deltas, delta)
	st.saveIndex()
	return nil
}

func (st *StateTree) CreateSnapshot(data []byte) (*BackupManifest, error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	backupID := fmt.Sprintf("snap-%d", time.Now().UnixNano())
	manifest := &BackupManifest{
		ID:        backupID,
		CreatedAt: time.Now(),
		Type:      "snapshot",
		Version:   1,
	}

	encrypted, err := st.encryptSnapshot(data)
	if err != nil {
		return nil, fmt.Errorf("encrypt snapshot: %w", err)
	}

	snapPath := filepath.Join(st.path, backupID+".snap")
	os.MkdirAll(filepath.Dir(snapPath), 0700)
	if err := os.WriteFile(snapPath, encrypted, 0600); err != nil {
		return nil, fmt.Errorf("write snapshot: %w", err)
	}

	checksum := sha256.Sum256(encrypted)
	manifest.Checksum = hex.EncodeToString(checksum[:])
	manifest.SizeBytes = int64(len(encrypted))

	st.fullSnapshot = manifest
	st.deltas = make([]Delta, 0)
	st.saveIndex()

	return manifest, nil
}

func (st *StateTree) Restore() ([]byte, error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	if st.fullSnapshot == nil {
		return nil, fmt.Errorf("no snapshot available")
	}

	snapData, err := st.readSnapshot(st.fullSnapshot.ID)
	if err != nil {
		return nil, fmt.Errorf("read snapshot: %w", err)
	}

	result := make([]byte, len(snapData))
	copy(result, snapData)

	for _, d := range st.deltas {
		result = append(result, d.Data...)
	}

	return result, nil
}

func (st *StateTree) IntegrityCheck() (bool, error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	for _, d := range st.deltas {
		checksum := sha256.Sum256(d.Data)
		if hex.EncodeToString(checksum[:]) != d.Checksum {
			return false, fmt.Errorf("delta %s: checksum mismatch", d.ID)
		}
		if d.ParentID != "" {
			found := false
			for _, prev := range st.deltas {
				if prev.ID == d.ParentID {
					found = true
					break
				}
			}
			if !found {
				return false, fmt.Errorf("delta %s: parent %s not found", d.ID, d.ParentID)
			}
		}
	}

	return true, nil
}

func (st *StateTree) DeltaCount() int {
	st.mu.Lock()
	defer st.mu.Unlock()
	return len(st.deltas)
}

func (st *StateTree) encryptDelta(delta Delta) ([]byte, error) {
	data, err := json.Marshal(delta)
	if err != nil {
		return nil, err
	}
	return st.encrypt(data)
}

func (st *StateTree) encryptSnapshot(data []byte) ([]byte, error) {
	return st.encrypt(data)
}

func (st *StateTree) encrypt(plaintext []byte) ([]byte, error) {
	key := sha256.Sum256(st.key)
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

func (st *StateTree) decrypt(ciphertext []byte) ([]byte, error) {
	key := sha256.Sum256(st.key)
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

func (st *StateTree) readSnapshot(id string) ([]byte, error) {
	snapPath := filepath.Join(st.path, id+".snap")
	encrypted, err := os.ReadFile(snapPath)
	if err != nil {
		return nil, err
	}
	return st.decrypt(encrypted)
}

func (st *StateTree) load() {
	indexPath := filepath.Join(st.path, "index.json")
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return
	}

	var idx struct {
		FullSnapshot *BackupManifest `json:"full_snapshot,omitempty"`
		Deltas       []Delta         `json:"deltas"`
	}

	if err := json.Unmarshal(data, &idx); err != nil {
		return
	}

	st.fullSnapshot = idx.FullSnapshot
	if idx.Deltas != nil {
		st.deltas = idx.Deltas
	}
}

func (st *StateTree) saveIndex() {
	idx := struct {
		FullSnapshot *BackupManifest `json:"full_snapshot,omitempty"`
		Deltas       []Delta         `json:"deltas"`
	}{
		FullSnapshot: st.fullSnapshot,
		Deltas:       st.deltas,
	}

	os.MkdirAll(st.path, 0700)
	indexPath := filepath.Join(st.path, "index.json")
	data, _ := json.MarshalIndent(idx, "", "  ")
	os.WriteFile(indexPath, data, 0600)
}
