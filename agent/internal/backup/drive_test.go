package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewGoogleDrive(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_drive")
	defer os.RemoveAll(path)

	gd := NewGoogleDrive(path)
	if gd == nil {
		t.Fatal("expected GoogleDrive instance")
	}
	if gd.IsAvailable() {
		t.Error("expected not available without auth")
	}
}

func TestGoogleDriveAuthenticateMissingToken(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_drive_auth")
	defer os.RemoveAll(path)

	gd := NewGoogleDrive(path)
	err := gd.Authenticate()
	if err == nil {
		t.Error("expected error for missing token")
	}
}

func TestGoogleDriveAuthenticateWithToken(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_drive_token")
	defer os.RemoveAll(path)

	os.MkdirAll(path, 0700)
	tokenContent := `{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`
	os.WriteFile(filepath.Join(path, "drive_token.json"), []byte(tokenContent), 0600)

	gd := NewGoogleDrive(path)
	err := gd.Authenticate()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !gd.IsAvailable() {
		t.Error("expected available after auth")
	}
}

func TestGoogleDriveUploadNotAuth(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_drive_upload")
	defer os.RemoveAll(path)

	gd := NewGoogleDrive(path)
	err := gd.Upload("test.txt", []byte("data"))
	if err == nil {
		t.Error("expected error without auth")
	}
}

func TestGoogleDriveDownloadNotAuth(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_drive_dl")
	defer os.RemoveAll(path)

	gd := NewGoogleDrive(path)
	_, err := gd.Download("some-id")
	if err == nil {
		t.Error("expected error without auth")
	}
}

func TestGoogleDriveListNotAuth(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_drive_list")
	defer os.RemoveAll(path)

	gd := NewGoogleDrive(path)
	_, err := gd.List()
	if err == nil {
		t.Error("expected error without auth")
	}
}
