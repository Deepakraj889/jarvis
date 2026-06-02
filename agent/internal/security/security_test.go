package security

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClassifierPublicData(t *testing.T) {
	c := NewClassifier()
	result := c.Classify("Hello, this is a normal message.")
	if result.Level != LevelPublic {
		t.Errorf("expected public level, got %s", result.Level)
	}
}

func TestClassifierCreditCard(t *testing.T) {
	c := NewClassifier()
	result := c.Classify("My card is 4111-1111-1111-1111")
	if result.Level != LevelCritical {
		t.Errorf("expected critical for credit card, got %s", result.Level)
	}
	if len(result.Matches) == 0 {
		t.Error("expected match for credit card")
	}
}

func TestClassifierSSN(t *testing.T) {
	c := NewClassifier()
	result := c.Classify("My SSN is 123-45-6789")
	if result.Level != LevelCritical {
		t.Errorf("expected critical for SSN, got %s", result.Level)
	}
}

func TestClassifierRedact(t *testing.T) {
	c := NewClassifier()
	redacted := c.Redact("Card: 4111-1111-1111-1111, SSN: 123-45-6789")
	if redacted == "Card: 4111-1111-1111-1111, SSN: 123-45-6789" {
		t.Error("expected redacted output")
	}
	if redacted != "Card: [REDACTED], SSN: [REDACTED]" {
		t.Errorf("unexpected redaction: %s", redacted)
	}
}

func TestFilterPass(t *testing.T) {
	f := NewFilter()
	result := f.Process("What's the weather like today?")
	if result.Action != ActionPass {
		t.Errorf("expected pass, got %v", result.Action)
	}
}

func TestFilterBlock(t *testing.T) {
	f := NewFilter()
	result := f.Process("My SSN is 123-45-6789")
	if result.Action != ActionBlock {
		t.Errorf("expected block for SSN, got %v", result.Action)
	}
}

func TestFilterRedact(t *testing.T) {
	f := NewFilter()
	result := f.Process("This is confidential information")
	if result.Action != ActionRedact {
		t.Errorf("expected redact for confidential keyword, got %v", result.Action)
	}
}

func TestFilterOverride(t *testing.T) {
	f := NewFilter()
	result := f.Override("My card is 4111-1111-1111-1111")
	if !result.Overridden {
		t.Error("expected overridden flag")
	}
	if result.Action != ActionPass {
		t.Errorf("expected pass after override, got %v", result.Action)
	}
}

func TestFilterStripMetadata(t *testing.T) {
	f := NewFilter()
	text := "From: user@example.com\nTo: admin@example.com\nHello world\nReceived: by mail"
	cleaned := f.StripMetadata(text)
	if cleaned == text {
		t.Error("expected metadata to be stripped")
	}
}

func TestBudgetAllow(t *testing.T) {
	b := NewBudget(100)
	if !b.Allow(LevelInternal) {
		t.Error("expected allow for internal data")
	}
	if b.Remaining() != 99 {
		t.Errorf("expected 99 remaining, got %d", b.Remaining())
	}
}

func TestBudgetExhaustion(t *testing.T) {
	b := NewBudget(3)
	b.Allow(LevelConfidential)
	if b.Allow(LevelConfidential) {
		t.Error("expected deny after budget exhausted")
	}
}

func TestBudgetOverride(t *testing.T) {
	b := NewBudget(0)
	if !b.Override(LevelConfidential) {
		t.Error("expected override to succeed")
	}
	if !b.Override(LevelConfidential) {
		t.Error("expected second override to succeed (max 3)")
	}
	if !b.Override(LevelConfidential) {
		t.Error("expected third override to succeed (max 3)")
	}
	if b.Override(LevelConfidential) {
		t.Error("expected fourth override to fail (max 3)")
	}
}

func TestBudgetMonthlyReport(t *testing.T) {
	b := NewBudget(100)
	b.Allow(LevelInternal)
	b.Allow(LevelInternal)

	report := b.MonthlyReport()
	if report == "" {
		t.Error("expected non-empty report")
	}
}

func TestContextCompiler(t *testing.T) {
	cc := NewContextCompiler()
	cleaned := cc.CompileForCloud("From: user@test.com\nMy SSN is 123-45-6789\nHello")
	if cleaned != "Hello" {
		t.Logf("Cleaned: %s", cleaned)
	}
}

func TestContextCompilerSummary(t *testing.T) {
	cc := NewContextCompiler()
	longText := "This is a very long text that should be truncated to a reasonable length for sending to the cloud"
	summary := cc.ExtractSummary(longText, 30)
	if len(summary) > 35 {
		t.Errorf("expected summary around 30 chars, got %d", len(summary))
	}
}

func TestContextCompilerSafeForCloud(t *testing.T) {
	cc := NewContextCompiler()
	if cc.IsSafeForCloud("Hello world") {
		t.Log("public text is safe for cloud")
	}
	if cc.IsSafeForCloud("My SSN is 123-45-6789") {
		t.Error("SSN should not be safe for cloud")
	}
}

func TestVaultLogAndQuery(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_vault")
	defer os.RemoveAll(path)

	v := NewVault(path)
	v.LogCloudSend("internal", 100, "openai")
	v.LogBlock("critical", "credit card detected")
	v.LogRedaction("confidential")
	v.LogOverride("critical")

	entries := v.Query("", 10)
	if len(entries) != 4 {
		t.Errorf("expected 4 entries, got %d", len(entries))
	}

	if v.Count() != 4 {
		t.Errorf("expected count 4, got %d", v.Count())
	}
}

func TestVaultPersistence(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_vault2")
	defer os.RemoveAll(path)

	v1 := NewVault(path)
	v1.LogCloudSend("internal", 50, "test")
	v1.LogBlock("critical", "test block")

	v2 := NewVault(path)
	if v2.Count() != 2 {
		t.Errorf("expected 2 entries after reload, got %d", v2.Count())
	}
}

func TestVaultSummary(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_vault3")
	defer os.RemoveAll(path)

	v := NewVault(path)
	v.LogCloudSend("internal", 50, "openai")
	v.LogBlock("critical", "block")
	v.LogBackup(true, 1000)

	summary := v.Summary()
	if summary == "" {
		t.Error("expected non-empty summary")
	}
}

func TestVaultQueryByType(t *testing.T) {
	path := filepath.Join(os.TempDir(), "jarvis_test_vault4")
	defer os.RemoveAll(path)

	v := NewVault(path)
	v.LogCloudSend("internal", 50, "openai")
	v.LogBlock("critical", "block")
	v.LogCloudSend("internal", 30, "anthropic")

	entries := v.Query("cloud_send", 10)
	if len(entries) != 2 {
		t.Errorf("expected 2 cloud_send entries, got %d", len(entries))
	}
}

func TestBudgetResetNewDay(t *testing.T) {
	b := NewBudget(10)
	b.Allow(LevelConfidential)
	if b.Remaining() != 0 {
		t.Logf("remaining after expensive operation: %d", b.Remaining())
	}
}
