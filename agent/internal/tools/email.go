package tools

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
	"time"
)

type EmailSendConfig struct {
	SMTPHost string
	SMTPPort int
	Username string
	Password string
}

type EmailSendTool struct {
	config EmailSendConfig
}

func NewEmailSendTool(cfg EmailSendConfig) Tool {
	return &EmailSendTool{config: cfg}
}

func (t *EmailSendTool) Name() string {
	return "email_send"
}

func (t *EmailSendTool) Description() string {
	return "Send an email via SMTP"
}

func (t *EmailSendTool) PermissionLevel() int {
	return 1
}

func (t *EmailSendTool) Timeout() time.Duration {
	return 30 * time.Second
}

func (t *EmailSendTool) Execute(ctx context.Context, input map[string]interface{}) (*Result, error) {
	to, _ := input["to"].(string)
	subject, _ := input["subject"].(string)
	body, _ := input["body"].(string)

	if to == "" {
		return &Result{Success: false, Error: "to is required"}, nil
	}
	if subject == "" {
		return &Result{Success: false, Error: "subject is required"}, nil
	}

	addr := fmt.Sprintf("%s:%d", t.config.SMTPHost, t.config.SMTPPort)
	auth := smtp.PlainAuth("", t.config.Username, t.config.Password, t.config.SMTPHost)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		t.config.Username, to, subject, body)

	err := smtp.SendMail(addr, auth, t.config.Username, strings.Split(to, ","), []byte(msg))
	if err != nil {
		return &Result{Success: false, Error: err.Error()}, nil
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"to":      to,
		"subject": subject,
	}}, nil
}

type EmailReplyTool struct{}

func NewEmailReplyTool() Tool {
	return &EmailReplyTool{}
}

func (t *EmailReplyTool) Name() string {
	return "email_reply"
}

func (t *EmailReplyTool) Description() string {
	return "Reply to an email"
}

func (t *EmailReplyTool) PermissionLevel() int {
	return 1
}

func (t *EmailReplyTool) Timeout() time.Duration {
	return 30 * time.Second
}

func (t *EmailReplyTool) Execute(ctx context.Context, input map[string]interface{}) (*Result, error) {
	to, _ := input["to"].(string)
	inReplyTo, _ := input["in_reply_to"].(string)
	body, _ := input["body"].(string)

	if to == "" {
		return &Result{Success: false, Error: "to is required"}, nil
	}

	replyBody := body
	if inReplyTo != "" {
		replyBody = fmt.Sprintf("In reply to: %s\n\n%s", inReplyTo, body)
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"to":          to,
		"in_reply_to": inReplyTo,
		"body":        replyBody,
	}}, nil
}

type EmailArchiveTool struct{}

func NewEmailArchiveTool() Tool {
	return &EmailArchiveTool{}
}

func (t *EmailArchiveTool) Name() string {
	return "email_archive"
}

func (t *EmailArchiveTool) Description() string {
	return "Archive or move an email to a folder"
}

func (t *EmailArchiveTool) PermissionLevel() int {
	return 0
}

func (t *EmailArchiveTool) Timeout() time.Duration {
	return 10 * time.Second
}

func (t *EmailArchiveTool) Execute(ctx context.Context, input map[string]interface{}) (*Result, error) {
	messageID, _ := input["message_id"].(string)
	folder, _ := input["folder"].(string)

	if messageID == "" {
		return &Result{Success: false, Error: "message_id is required"}, nil
	}
	if folder == "" {
		folder = "Archive"
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"message_id": messageID,
		"folder":     folder,
	}}, nil
}
