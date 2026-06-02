package drive

import (
	"testing"
	"time"
)

func TestNewSystem(t *testing.T) {
	s := New()
	if s == nil {
		t.Fatal("expected system")
	}
	defer s.Stop()
}

func TestRegisterAndList(t *testing.T) {
	s := New()
	defer s.Stop()

	s.Register(&Concern{
		Type:        "periodic",
		Description: "test concern",
		Priority:    5,
		Interval:    1 * time.Minute,
	})

	concerns := s.List()
	if len(concerns) != 1 {
		t.Errorf("expected 1 concern, got %d", len(concerns))
	}
}

func TestEvents(t *testing.T) {
	s := New()
	s.SetTickInterval(100 * time.Millisecond)
	s.Register(&Concern{
		Type:        "periodic",
		Description: "fast concern",
		Priority:    5,
		Interval:    200 * time.Millisecond,
	})

	s.Start()
	defer s.Stop()

	select {
	case event := <-s.Events():
		if event.Type != "periodic" {
			t.Errorf("expected periodic type, got %s", event.Type)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for drive event")
	}
}

func TestUnregister(t *testing.T) {
	s := New()
	defer s.Stop()

	s.Register(&Concern{
		ID:          "test-concern",
		Type:        "periodic",
		Description: "test concern",
		Priority:    5,
		Interval:    100 * time.Millisecond,
	})

	s.Unregister("test-concern")

	concerns := s.List()
	if len(concerns) != 0 {
		t.Errorf("expected 0 concerns after unregister, got %d", len(concerns))
	}
}

func TestAddSeedConcerns(t *testing.T) {
	s := New()
	defer s.Stop()

	s.AddSeedConcerns()

	concerns := s.List()
	if len(concerns) != 5 {
		t.Errorf("expected 5 seed concerns, got %d", len(concerns))
	}
}

func TestMultipleConcerns(t *testing.T) {
	s := New()
	s.SetTickInterval(50 * time.Millisecond)

	for i := 0; i < 5; i++ {
		s.Register(&Concern{
			Type:        "test",
			Description: "concern",
			Priority:    5,
			Interval:    100 * time.Millisecond,
		})
	}

	s.Start()
	defer s.Stop()

	time.Sleep(300 * time.Millisecond)

	count := 0
	for {
		select {
		case <-s.Events():
			count++
		default:
			if count >= 3 {
				return
			}
			time.Sleep(50 * time.Millisecond)
			if count > 20 {
				t.Logf("got %d events, stopping check", count)
				return
			}
		}
	}
}
