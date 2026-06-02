package voice

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

type TTS struct {
	mu        sync.Mutex
	modelPath string
	enabled   bool
}

type Config struct {
	ModelPath string
	Enabled   bool
}

func New(cfg Config) *TTS {
	modelPath := cfg.ModelPath
	if modelPath == "" {
		home, _ := os.UserHomeDir()
		modelPath = filepath.Join(home, ".jarvis", "voice", "model.onnx")
	}

	return &TTS{
		modelPath: modelPath,
		enabled:   cfg.Enabled,
	}
}

func (t *TTS) Speak(text string) error {
	if !t.enabled {
		return nil
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	piperPath := t.findPiper()
	if piperPath == "" {
		return fmt.Errorf("piper TTS not found")
	}

	cmd := exec.Command(piperPath,
		"--model", t.modelPath,
		"--output-raw",
	)
	cmd.Stdin = nil

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("stdin pipe: %w", err)
	}

	go func() {
		defer stdin.Close()
		stdin.Write([]byte(text))
	}()

	return cmd.Run()
}

func (t *TTS) IsAvailable() bool {
	if !t.enabled {
		return false
	}
	if _, err := os.Stat(t.modelPath); os.IsNotExist(err) {
		return false
	}
	return t.findPiper() != ""
}

func (t *TTS) findPiper() string {
	names := []string{"piper", "piper.exe", "piper-tts", "piper-tts.exe"}
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}
