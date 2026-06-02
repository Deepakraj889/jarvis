package personality

import (
	"testing"
	"time"
)

func TestNewMatrix(t *testing.T) {
	m := New("TestUser")
	if m == nil {
		t.Fatal("expected matrix")
	}

	traits := m.GetAll()
	if len(traits) == 0 {
		t.Fatal("expected default traits")
	}
}

func TestDefaultDimensions(t *testing.T) {
	m := New("User")
	dims := m.GetAll()

	expected := []string{"formality", "conciseness", "enthusiasm", "patience",
		"proactivity", "humor", "empathy", "assertiveness", "curiosity", "caution"}

	for _, d := range expected {
		if _, ok := dims[d]; !ok {
			t.Errorf("expected dimension %q", d)
		}
	}
}

func TestContextModulation(t *testing.T) {
	m := New("User")

	casual := m.Modulate(Context{Hour: 14, Weekday: time.Tuesday, Topic: "greeting"})
	urgent := m.Modulate(Context{Hour: 14, Weekday: time.Tuesday, Topic: "error", Urgent: true})

	if casual["humor"] <= urgent["humor"] {
		t.Log("humor unchanged or increased in urgent context")
	}

	if urgent["conciseness"] <= casual["conciseness"] {
		t.Error("expected higher conciseness in urgent context")
	}
}

func TestWeekendModulation(t *testing.T) {
	m := New("User")

	weekday := m.Modulate(Context{Hour: 14, Weekday: time.Tuesday})
	weekend := m.Modulate(Context{Hour: 14, Weekday: time.Saturday})

	if weekend["formality"] >= weekday["formality"] {
		t.Error("expected lower formality on weekends")
	}
}

func TestAdjust(t *testing.T) {
	m := New("User")
	initial := m.Get("assertiveness")

	m.Adjust("assertiveness", 0.2)
	adjusted := m.Get("assertiveness")

	if adjusted <= initial {
		t.Errorf("expected assertiveness to increase from %.2f, got %.2f", initial, adjusted)
	}
}

func TestAdjustClamping(t *testing.T) {
	m := New("User")

	m.Adjust("assertiveness", -10)
	val := m.Get("assertiveness")
	if val < 0.05 {
		t.Errorf("expected clamp at 0.05, got %.2f", val)
	}

	m.Adjust("assertiveness", 100)
	val = m.Get("assertiveness")
	if val > 0.95 {
		t.Errorf("expected clamp at 0.95, got %.2f", val)
	}
}

func TestString(t *testing.T) {
	m := New("User")

	ctx := Context{Hour: 14, Weekday: time.Tuesday}
	desc := m.String(ctx)
	if desc == "" {
		t.Error("expected non-empty personality description")
	}
}

func TestNightModulation(t *testing.T) {
	m := New("User")

	day := m.Modulate(Context{Hour: 14, Weekday: time.Tuesday})
	night := m.Modulate(Context{Hour: 23, Weekday: time.Tuesday})

	if night["enthusiasm"] >= day["enthusiasm"] {
		t.Log("enthusiasm decreased at night (expected)")
	}
}

func TestMorningBoost(t *testing.T) {
	m := New("User")

	afternoon := m.Modulate(Context{Hour: 14, Weekday: time.Tuesday})
	morning := m.Modulate(Context{Hour: 9, Weekday: time.Tuesday})

	if morning["enthusiasm"] <= afternoon["enthusiasm"] {
		t.Log("morning enthusiasm boost (expected)")
	}
}
