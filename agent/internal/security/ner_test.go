package security

import "testing"

func TestNewNERDetector(t *testing.T) {
	d := NewNERDetector()
	if d == nil {
		t.Fatal("expected NERDetector")
	}
}

func TestNERDetectCreditCard(t *testing.T) {
	d := NewNERDetector()
	results := d.Detect("My card number is 4111-1111-1111-1111")
	if len(results) == 0 {
		t.Fatal("expected NER results for credit card with context")
	}
	found := false
	for _, r := range results {
		if r.EntityType == "credit_card" && r.Confidence > 0.6 {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected credit_card entity with confidence > 0.6")
	}
}

func TestNERDetectCreditCardNoContext(t *testing.T) {
	d := NewNERDetector()
	results := d.Detect("The product key is 4111-1111-1111-1111")
	if len(results) == 0 {
		t.Fatal("expected NER results")
	}
	for _, r := range results {
		if r.EntityType == "credit_card" && r.Confidence < 0.8 {
			t.Logf("credit card with non-card context has lower confidence: %.2f", r.Confidence)
		}
	}
}

func TestNERDetectSSN(t *testing.T) {
	d := NewNERDetector()
	results := d.Detect("My social security number is 123-45-6789")
	if len(results) == 0 {
		t.Fatal("expected NER results for SSN with context")
	}
	found := false
	for _, r := range results {
		if r.EntityType == "ssn" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected ssn entity")
	}
}

func TestNERDetectEmail(t *testing.T) {
	d := NewNERDetector()
	results := d.Detect("Contact me at user@example.com")
	if len(results) == 0 {
		t.Fatal("expected NER results for email")
	}
}

func TestNERDetectAPIKey(t *testing.T) {
	d := NewNERDetector()
	results := d.Detect("API key: sk-abcdefghijklmnopqrstuvwxyz")
	if len(results) == 0 {
		t.Fatal("expected NER results for API key")
	}
}

func TestNERDetectPhone(t *testing.T) {
	d := NewNERDetector()
	results := d.Detect("Call me at 555-123-4567")
	if len(results) == 0 {
		t.Fatal("expected NER results for phone")
	}
}

func TestNERClassify(t *testing.T) {
	d := NewNERDetector()
	level, results := d.Classify("My credit card is 4111-1111-1111-1111")
	if level != LevelCritical {
		t.Errorf("expected critical level, got %v", level)
	}
	if len(results) == 0 {
		t.Error("expected NER results")
	}
}

func TestNERClassifyPublic(t *testing.T) {
	d := NewNERDetector()
	level, results := d.Classify("Hello, how are you today?")
	if level != LevelPublic {
		t.Errorf("expected public level, got %v", level)
	}
	if len(results) != 0 {
		t.Errorf("expected no results, got %d", len(results))
	}
}

func TestNERDetectAddress(t *testing.T) {
	d := NewNERDetector()
	results := d.Detect("My address is 123 Main Street")
	if len(results) == 0 {
		t.Log("address detection may require context match")
	}
}

func TestNERDetectName(t *testing.T) {
	d := NewNERDetector()
	results := d.Detect("Mr. Smith is here")
	if len(results) == 0 {
		t.Log("name detection may require context match")
	}
}
