package communication

import (
	"testing"
	"time"
)

func TestNewQueue(t *testing.T) {
	q := NewQueue()
	if q == nil {
		t.Fatal("expected queue")
	}
	if q.Len() != 0 {
		t.Errorf("expected empty queue, got %d", q.Len())
	}
}

func TestEnqueueAndDeliver(t *testing.T) {
	q := NewQueue()

	delivered := make(chan Message, 10)
	q.Start(func(msg Message) {
		delivered <- msg
	})
	defer q.Stop()

	q.EnqueueImmediate("test message", 5)

	select {
	case msg := <-delivered:
		if msg.Text != "test message" {
			t.Errorf("expected 'test message', got %s", msg.Text)
		}
		if !msg.Delivered {
			t.Error("expected message to be marked delivered")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for delivery")
	}
}

func TestPriorityOrder(t *testing.T) {
	q := NewQueue()

	var delivered []Message
	q.Start(func(msg Message) {
		delivered = append(delivered, msg)
	})
	defer q.Stop()

	q.EnqueueImmediate("low", 1)
	q.EnqueueImmediate("high", 10)
	q.EnqueueImmediate("medium", 5)

	time.Sleep(200 * time.Millisecond)

	if len(delivered) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(delivered))
	}

	if delivered[0].Text != "high" {
		t.Errorf("expected 'high' first, got %s", delivered[0].Text)
	}
	if delivered[2].Text != "low" {
		t.Errorf("expected 'low' last, got %s", delivered[2].Text)
	}
}

func TestEnqueueVisualCard(t *testing.T) {
	q := NewQueue()

	delivered := make(chan Message, 1)
	q.Start(func(msg Message) {
		delivered <- msg
	})
	defer q.Stop()

	q.EnqueueVisualCard("spoken text", "visual card", 5)

	select {
	case msg := <-delivered:
		if msg.Text != "spoken text" {
			t.Errorf("expected 'spoken text', got %s", msg.Text)
		}
		if msg.VisualCard != "visual card" {
			t.Errorf("expected 'visual card', got %s", msg.VisualCard)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestQueueClear(t *testing.T) {
	q := NewQueue()
	q.EnqueueImmediate("msg1", 1)
	q.EnqueueImmediate("msg2", 2)

	if q.Len() != 2 {
		t.Errorf("expected 2 messages, got %d", q.Len())
	}

	q.Clear()
	if q.Len() != 0 {
		t.Errorf("expected 0 messages after clear, got %d", q.Len())
	}
}

func TestVoiceSpeak(t *testing.T) {
	q := NewQueue()
	vp := NewVoiceProtocol(q)

	delivered := make(chan Message, 1)
	q.Start(func(msg Message) {
		delivered <- msg
	})
	defer q.Stop()

	vp.Speak("hello world", 5)

	select {
	case msg := <-delivered:
		if msg.Text != "hello world" {
			t.Errorf("expected 'hello world', got %s", msg.Text)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestVoiceSpeakWithCard(t *testing.T) {
	q := NewQueue()
	vp := NewVoiceProtocol(q)

	delivered := make(chan Message, 1)
	q.Start(func(msg Message) {
		delivered <- msg
	})
	defer q.Stop()

	vp.SpeakWithCard("short", "detailed card content", 5)

	select {
	case msg := <-delivered:
		if msg.VisualCard != "detailed card content" {
			t.Errorf("expected visual card, got %s", msg.VisualCard)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestVoiceSpeakWithFull(t *testing.T) {
	q := NewQueue()
	vp := NewVoiceProtocol(q)

	delivered := make(chan Message, 1)
	q.Start(func(msg Message) {
		delivered <- msg
	})
	defer q.Stop()

	vp.SpeakWithFull("spoken", "card", "very long full text content here", 5)

	select {
	case msg := <-delivered:
		if msg.Text != "spoken" {
			t.Errorf("expected spoken text, got %s", msg.Text)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestMultipleDeliveries(t *testing.T) {
	q := NewQueue()

	count := 0
	q.Start(func(msg Message) {
		count++
	})
	defer q.Stop()

	for i := 0; i < 10; i++ {
		q.EnqueueImmediate("msg", i)
	}

	time.Sleep(200 * time.Millisecond)

	if count != 10 {
		t.Errorf("expected 10 deliveries, got %d", count)
	}
}
