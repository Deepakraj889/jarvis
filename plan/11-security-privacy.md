# Security & Privacy: Targeted Protection

## 3 Simple Rules

### Rule 1: Critical Data NEVER Leaves
Detection: Quantized local NER model (GLiNER-nano, ~50MB RAM) tuned for PII — understands semantic context, not just patterns.
Action: Block entirely. Never sent to cloud. Never stored in plaintext.

### Rule 2: Confidential Text Is Controlled
Detection: GLiNER-nano + keyword fallback. Understands context: knows "my card number is 4111..." is PII but "product key: 4111-XYZ" is not.
Action: Redact surrounding text before cloud send. User can override (one-time, confirmed twice, logged).

### Rule 3: Everything Else Is Open
Emails, calendar, files, web searches — sent as compiled context. No permission prompts.

## Implementation
```go
type SecurityFilter struct {
    NERModel    PIIModel  // GLiNER-nano, quantized, ~50MB RAM, local
    FallbackPatterns []regexp.Regexp  // backup for NER misses
}

func (s *SecurityFilter) ProcessForCloud(input string) (safeOutput string, blocked bool)
```

## Configuration
Secrets stored in OS keystore (Windows DPAPI, macOS Keychain, Linux Secret Service). Never in config files.

## Lightweight Audit
Simple log of security events: cloud sends (classified), blocks, redactions, overrides. 1000 entries max, oldest auto-pruned.

## Privacy Budget
Daily limit of "privacy units." Internal = 1 unit, Confidential = 10 units. When budget exhausted → block further cloud sends until next day.

## Local-First Processing
Tool calls execute locally. Context compiler strips identity metadata before cloud send. Raw emails/files NEVER leave the machine.
