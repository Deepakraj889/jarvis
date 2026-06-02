package tools

import (
	"context"
	"testing"
)

func TestEmailSendTool(t *testing.T) {
	tool := &EmailSendTool{
		config: EmailSendConfig{
			SMTPHost: "localhost",
			SMTPPort: 25,
			Username: "",
			Password: "",
		},
	}

	if tool.Name() != "email_send" {
		t.Errorf("expected email_send, got %s", tool.Name())
	}
	if tool.PermissionLevel() != 1 {
		t.Errorf("expected permission 1, got %d", tool.PermissionLevel())
	}

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"to":      "test@example.com",
		"subject": "Hello",
		"body":    "Test message",
	})
	if err != nil {
		t.Logf("Execute returned error: %v", err)
	} else if result != nil && !result.Success {
		t.Logf("Send failed: %s", result.Error)
	}
}

func TestEmailReplyTool(t *testing.T) {
	tool := &EmailReplyTool{}
	if tool.Name() != "email_reply" {
		t.Errorf("expected email_reply, got %s", tool.Name())
	}
	if tool.PermissionLevel() != 1 {
		t.Errorf("expected permission 1, got %d", tool.PermissionLevel())
	}
}

func TestEmailArchiveTool(t *testing.T) {
	tool := &EmailArchiveTool{}
	if tool.Name() != "email_archive" {
		t.Errorf("expected email_archive, got %s", tool.Name())
	}
	if tool.PermissionLevel() != 0 {
		t.Errorf("expected permission 0, got %d", tool.PermissionLevel())
	}
}

func TestCalendarQueryTool(t *testing.T) {
	tool := &CalendarQueryTool{}
	if tool.Name() != "calendar_query" {
		t.Errorf("expected calendar_query, got %s", tool.Name())
	}
	if tool.PermissionLevel() != 0 {
		t.Errorf("expected permission 0, got %d", tool.PermissionLevel())
	}

	result, err := tool.Execute(context.Background(), map[string]interface{}{
		"start": "2026-06-01T00:00:00Z",
		"end":   "2026-06-07T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !result.Success {
		t.Fatalf("calendar query failed: %s", result.Error)
	}
	if result.Data["start"] == nil {
		t.Error("expected start in result")
	}
}

func TestAccountDeleteTool(t *testing.T) {
	tool := &AccountDeleteTool{}
	if tool.Name() != "account_delete" {
		t.Errorf("expected account_delete, got %s", tool.Name())
	}
	if tool.PermissionLevel() != 2 {
		t.Errorf("expected permission 2, got %d", tool.PermissionLevel())
	}
}

func TestAccountModifyTool(t *testing.T) {
	tool := &AccountModifyTool{}
	if tool.Name() != "account_modify" {
		t.Errorf("expected account_modify, got %s", tool.Name())
	}
	if tool.PermissionLevel() != 2 {
		t.Errorf("expected permission 2, got %d", tool.PermissionLevel())
	}
}

func TestOSSettingModifyTool(t *testing.T) {
	tool := &OSSettingModifyTool{}
	if tool.Name() != "os_setting_modify" {
		t.Errorf("expected os_setting_modify, got %s", tool.Name())
	}
	if tool.PermissionLevel() != 1 {
		t.Errorf("expected permission 1, got %d", tool.PermissionLevel())
	}
}

func TestServiceInstallTool(t *testing.T) {
	tool := &ServiceInstallTool{}
	if tool.Name() != "service_install" {
		t.Errorf("expected service_install, got %s", tool.Name())
	}
	if tool.PermissionLevel() != 2 {
		t.Errorf("expected permission 2, got %d", tool.PermissionLevel())
	}
}

func TestRegistryHasNewTools(t *testing.T) {
	r := NewRegistry()
	expected := []string{
		"read_file", "write_file", "list_dir", "web_fetch",
		"system_info", "notify", "memory_query",
		"file_delete", "command_execute",
		"email_send", "email_reply", "email_archive",
		"calendar_query",
		"account_delete", "account_modify",
		"os_setting_modify", "service_install",
	}

	for _, name := range expected {
		_, ok := r.Get(name)
		if !ok {
			t.Errorf("expected tool %q to be registered", name)
		}
	}
}

func TestCalendarQueryNoDates(t *testing.T) {
	tool := &CalendarQueryTool{}
	result, err := tool.Execute(context.Background(), nil)
	if err != nil {
		t.Fatalf("Execute without args: %v", err)
	}
	if !result.Success {
		t.Fatalf("failed without args: %s", result.Error)
	}
}

func TestEmailSendToolDescription(t *testing.T) {
	tool := &EmailSendTool{}
	desc := tool.Description()
	if desc == "" {
		t.Error("expected non-empty description")
	}
}

func TestServiceInstallToolTimeout(t *testing.T) {
	tool := &ServiceInstallTool{}
	if tool.Timeout() <= 0 {
		t.Errorf("expected positive timeout, got %v", tool.Timeout())
	}
}
