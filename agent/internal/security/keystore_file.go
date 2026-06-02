package security

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type fileKeystore struct {
	mu   sync.Mutex
	path string
	data map[string]string
}

func newFileKeystore(path string) *fileKeystore {
	return &fileKeystore{
		path: path,
		data: make(map[string]string),
	}
}

func (f *fileKeystore) load() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	raw, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	if len(raw) == 0 {
		return nil
	}

	decoded, err := base64.StdEncoding.DecodeString(string(raw))
	if err != nil {
		return err
	}

	lines := strings.Split(string(decoded), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			f.data[parts[0]] = parts[1]
		}
	}
	return nil
}

func (f *fileKeystore) save() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	var sb strings.Builder
	for k, v := range f.data {
		sb.WriteString(k)
		sb.WriteString(":")
		sb.WriteString(v)
		sb.WriteString("\n")
	}

	encoded := base64.StdEncoding.EncodeToString([]byte(sb.String()))

	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return os.WriteFile(f.path, []byte(encoded), 0600)
}

func storeFallback(key, value string) error {
	path := filepath.Join(configDir(), "keystore.db")
	ks := newFileKeystore(path)
	if err := ks.load(); err != nil {
		return err
	}
	ks.data[key] = value
	return ks.save()
}

func getFallback(key string) (string, error) {
	path := filepath.Join(configDir(), "keystore.db")
	ks := newFileKeystore(path)
	if err := ks.load(); err != nil {
		return "", err
	}
	val, ok := ks.data[key]
	if !ok {
		return "", ErrNotFound
	}
	return val, nil
}

func deleteFallback(key string) error {
	path := filepath.Join(configDir(), "keystore.db")
	ks := newFileKeystore(path)
	if err := ks.load(); err != nil {
		return err
	}
	delete(ks.data, key)
	return ks.save()
}

func configDir() string {
	dir, _ := os.UserHomeDir()
	return filepath.Join(dir, ".jarvis")
}
