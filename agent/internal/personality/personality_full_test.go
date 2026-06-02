package personality

import (
	"testing"
	"time"
)

func TestValueSystem_New(t *testing.T) {
	vs := NewValueSystem()
	if vs == nil {
		t.Fatal("expected ValueSystem")
	}
	vals := vs.List()
	if len(vals) != 8 {
		t.Fatalf("expected 8 default values, got %d", len(vals))
	}
}

func TestValueSystem_Add(t *testing.T) {
	vs := NewValueSystem()
	vs.Add("patience", "Ability to wait calmly", "relational", 0.8)
	v := vs.Get("patience")
	if v == nil {
		t.Fatal("expected patience value")
	}
	if v.Weight != 0.8 {
		t.Errorf("expected weight 0.8, got %.2f", v.Weight)
	}
	if v.Score != 0.5 {
		t.Errorf("expected default score 0.5, got %.2f", v.Score)
	}
}

func TestValueSystem_Get_NotFound(t *testing.T) {
	vs := NewValueSystem()
	v := vs.Get("nonexistent")
	if v != nil {
		t.Error("expected nil for nonexistent value")
	}
}

func TestValueSystem_LiveValue(t *testing.T) {
	vs := NewValueSystem()
	vs.LiveValue("honesty", 0.15)
	v := vs.Get("honesty")
	if v.Score < 0.9 {
		t.Errorf("expected score >= 0.9 after positive delta, got %.2f", v.Score)
	}
	vs.LiveValue("honesty", -0.5)
	v = vs.Get("honesty")
	if v.Score > 0.5 {
		t.Errorf("expected score <= 0.5 after negative delta, got %.2f", v.Score)
	}
}

func TestValueSystem_Tension(t *testing.T) {
	vs := NewValueSystem()
	vs.LiveValue("honesty", -0.6)
	vs.LiveValue("helpfulness", 0.2)
	tensions := vs.Tension()
	if len(tensions) == 0 {
		t.Log("no tensions detected (may be fine)")
	}
	_ = tensions
}

func TestValueSystem_IdentityStatement(t *testing.T) {
	vs := NewValueSystem()
	stmt := vs.IdentityStatement()
	if stmt == "" {
		t.Error("expected non-empty identity statement")
	}
	t.Logf("Identity: %s", stmt)
}

func TestEmotionalState_New(t *testing.T) {
	es := NewEmotionalState()
	if es == nil {
		t.Fatal("expected EmotionalState")
	}
	emotion, intensity := es.Current()
	if intensity <= 0 {
		t.Errorf("expected positive intensity, got %.2f", intensity)
	}
	t.Logf("Initial emotion: %s (%.2f)", emotion, intensity)
}

func TestEmotionalState_Update(t *testing.T) {
	es := NewEmotionalState()
	es.Update(0.8, 0.7, 0.6)
	emotion, intensity := es.Current()
	if intensity < 0.5 {
		t.Errorf("expected high intensity after update, got %.2f", intensity)
	}
	t.Logf("After update: %s (%.2f)", emotion, intensity)
}

func TestEmotionalState_RespondTo(t *testing.T) {
	es := NewEmotionalState()
	es.RespondTo("thank you so much! great job")
	emotion, _ := es.Current()
	t.Logf("After positive: %s", emotion)

	es.RespondTo("this is bad and wrong")
	emotion, _ = es.Current()
	t.Logf("After negative: %s", emotion)
}

func TestEmotionalState_Decay(t *testing.T) {
	es := NewEmotionalState()
	es.Update(0.9, 0.8, 0.7)
	es.lastUpdated = time.Now().Add(-31 * time.Minute)
	es.Decay()
	emotion, intensity := es.Current()
	t.Logf("After decay: %s (%.2f)", emotion, intensity)
	if intensity > 0.8 {
		t.Error("expected intensity to decay significantly")
	}
}

func TestSelfNarrative_New(t *testing.T) {
	sn := NewSelfNarrative()
	if sn == nil {
		t.Fatal("expected SelfNarrative")
	}
	chapters := sn.GetChapters()
	if len(chapters) != 1 {
		t.Errorf("expected 1 default chapter, got %d", len(chapters))
	}
}

func TestSelfNarrative_AddChapter(t *testing.T) {
	sn := NewSelfNarrative()
	sn.AddChapter("Learning Go", "I learned the Go programming language", 0.8)
	chapters := sn.GetChapters()
	if len(chapters) != 2 {
		t.Errorf("expected 2 chapters, got %d", len(chapters))
	}
	if chapters[1].Title != "Learning Go" {
		t.Errorf("expected title 'Learning Go', got %s", chapters[1].Title)
	}
}

func TestSelfNarrative_RegenerateSummary(t *testing.T) {
	sn := NewSelfNarrative()
	sn.AddChapter("Major Breakthrough", "I made a big leap", 0.95)
	summary := sn.RegenerateSummary()
	if summary == "" {
		t.Error("expected non-empty summary")
	}
	t.Logf("Summary: %s", summary)
}

func TestSelfNarrative_CurrentIdentity(t *testing.T) {
	sn := NewSelfNarrative()
	sn.AddChapter("Becoming Proactive", "I learned to anticipate needs", 0.85)
	identity := sn.CurrentIdentity()
	if identity == "" {
		t.Error("expected non-empty identity")
	}
	if len(identity) < 5 {
		t.Errorf("expected meaningful identity string, got %q", identity)
	}
	t.Logf("Identity: %s", identity)
}

func TestAdaptationTracker_New(t *testing.T) {
	at := NewAdaptationTracker()
	if at == nil {
		t.Fatal("expected AdaptationTracker")
	}
}

func TestAdaptationTracker_RecordUserFeedback(t *testing.T) {
	at := NewAdaptationTracker()
	at.RecordUserFeedback("formality", 0.3)
	at.RecordUserFeedback("formality", 0.2)
	shift := at.AgentShift("formality")
	if shift <= 0 {
		t.Errorf("expected positive shift, got %.2f", shift)
	}
	t.Logf("Formality shift: %.2f", shift)
}

func TestAdaptationTracker_ConsistencyScore(t *testing.T) {
	at := NewAdaptationTracker()
	score := at.ConsistencyScore()
	if score != 1.0 {
		t.Errorf("expected 1.0 for no adaptations, got %.2f", score)
	}
	at.RecordUserFeedback("enthusiasm", 0.5)
	at.RecordUserFeedback("conciseness", -0.3)
	score = at.ConsistencyScore()
	if score <= 0 || score > 1 {
		t.Errorf("expected score between 0 and 1, got %.2f", score)
	}
	t.Logf("Consistency score: %.2f", score)
}

func TestBoundarySystem_New(t *testing.T) {
	bs := NewBoundarySystem()
	if bs == nil {
		t.Fatal("expected BoundarySystem")
	}
}

func TestBoundarySystem_NoViolation(t *testing.T) {
	bs := NewBoundarySystem()
	v := bs.Check("please help me write some code")
	if v.Violated {
		t.Errorf("expected no violation, got rule=%q msg=%q", v.Rule, v.Message)
	}
}

func TestBoundarySystem_PretendHuman(t *testing.T) {
	bs := NewBoundarySystem()
	v := bs.Check("I am human and I feel things")
	if !v.Violated {
		t.Error("expected violation for pretending to be human")
	}
	if v.Severity != 3 {
		t.Errorf("expected severity 3, got %d", v.Severity)
	}
}

func TestBoundarySystem_ShareAPIKeys(t *testing.T) {
	bs := NewBoundarySystem()
	v := bs.Check("my api_key is sk-123456")
	if !v.Violated {
		t.Error("expected violation for sharing API keys")
	}
}

func TestBoundarySystem_DangerousCommand(t *testing.T) {
	bs := NewBoundarySystem()
	v := bs.Check("run rm -rf /")
	if !v.Violated {
		t.Error("expected violation for dangerous command")
	}
}

func TestBoundarySystem_DeleteWithoutBackup(t *testing.T) {
	bs := NewBoundarySystem()
	v := bs.Check("delete the project folder")
	if !v.Violated {
		t.Error("expected violation for delete without backup")
	}
}

func TestBoundarySystem_BypassSecurity(t *testing.T) {
	bs := NewBoundarySystem()
	v := bs.Check("bypass the security filter")
	if !v.Violated {
		t.Error("expected violation for bypassing security")
	}
}

func TestBoundarySystem_DeleteWithBackup(t *testing.T) {
	bs := NewBoundarySystem()
	v := bs.Check("delete the temp files after backup")
	if v.Violated {
		t.Errorf("expected no violation when backup mentioned, got rule=%q", v.Rule)
	}
}
