package backup

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type FileInfo struct {
	ID   string
	Name string
	Size int64
}

type GoogleDrive struct {
	client     *http.Client
	configPath string
	enabled    bool
}

type driveFile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size,omitempty"`
}

type driveFileList struct {
	Files []driveFile `json:"files"`
}

type driveToken struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func NewGoogleDrive(configDir string) *GoogleDrive {
	return &GoogleDrive{
		client:     &http.Client{},
		configPath: filepath.Join(configDir, "drive_token.json"),
		enabled:    false,
	}
}

func (gd *GoogleDrive) Authenticate() error {
	data, err := os.ReadFile(gd.configPath)
	if err != nil {
		tokenPath := filepath.Join(filepath.Dir(gd.configPath), "google_drive_token")
		data, err = os.ReadFile(tokenPath)
		if err != nil {
			return fmt.Errorf("google drive token not found: %w", err)
		}
	}

	var tok driveToken
	if err := json.Unmarshal(data, &tok); err != nil {
		return fmt.Errorf("invalid token: %w", err)
	}

	gd.client = &http.Client{}
	gd.enabled = true
	return nil
}

func (gd *GoogleDrive) Upload(filename string, data []byte) error {
	if !gd.enabled {
		return fmt.Errorf("google drive not authenticated")
	}

	token, err := gd.readToken()
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	metadata := fmt.Sprintf(`{"name":"%s","parents":[]}`, jsonEscape(filename))
	if err := writer.WriteField("metadata", metadata); err != nil {
		return err
	}

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return err
	}
	if _, err := part.Write(data); err != nil {
		return err
	}

	if err := writer.Close(); err != nil {
		return err
	}

	req, err := http.NewRequest("POST", "https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart", &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := gd.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload failed: %s", string(body))
	}

	return nil
}

func (gd *GoogleDrive) Download(fileID string) ([]byte, error) {
	if !gd.enabled {
		return nil, fmt.Errorf("google drive not authenticated")
	}

	token, err := gd.readToken()
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("GET", fmt.Sprintf("https://www.googleapis.com/drive/v3/files/%s?alt=media", fileID), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := gd.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("download failed: status %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func (gd *GoogleDrive) List() ([]FileInfo, error) {
	if !gd.enabled {
		return nil, fmt.Errorf("google drive not authenticated")
	}

	token, err := gd.readToken()
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("GET", "https://www.googleapis.com/drive/v3/files?fields=files(id,name,size)", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := gd.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var list driveFileList
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, err
	}

	result := make([]FileInfo, len(list.Files))
	for i, f := range list.Files {
		result[i] = FileInfo{ID: f.ID, Name: f.Name, Size: f.Size}
	}
	return result, nil
}

func (gd *GoogleDrive) IsAvailable() bool {
	return gd.enabled
}

func (gd *GoogleDrive) readToken() (string, error) {
	data, err := os.ReadFile(gd.configPath)
	if err != nil {
		return "", fmt.Errorf("token file not found: %w", err)
	}
	var tok driveToken
	if err := json.Unmarshal(data, &tok); err != nil {
		return "", err
	}
	if tok.TokenType == "" {
		tok.TokenType = "Bearer"
	}
	return tok.AccessToken, nil
}

func jsonEscape(s string) string {
	escaped := strings.ReplaceAll(s, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
	escaped = strings.ReplaceAll(escaped, "\n", "\\n")
	escaped = strings.ReplaceAll(escaped, "\r", "\\r")
	escaped = strings.ReplaceAll(escaped, "\t", "\\t")
	return escaped
}

func generateBoundary() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (gd *GoogleDrive) writeBoundary(w *multipart.Writer) error {
	_, err := w.CreateFormField("")
	return err
}
