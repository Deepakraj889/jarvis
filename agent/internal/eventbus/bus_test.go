package eventbus

import (
	"sync"
	"testing"
	"time"
)

func TestPublishSubscribe(t *testing.T) {
	b := New(DefaultConfig())
	defer b.Close()

	received := make(chan Event, 1)
	sub := b.Subscribe("test", func(e Event) {
		received <- e
	})
	defer sub.Unsubscribe()

	event := Event{
		Source:   "test",
		Type:     "test_event",
		Priority: 1,
		Payload:  "hello",
	}

	b.Publish(event)

	select {
	case e := <-received:
		if e.Type != "test_event" {
			t.Errorf("expected test_event, got %s", e.Type)
		}
		if e.Payload != "hello" {
			t.Errorf("expected hello, got %v", e.Payload)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for event")
	}
}

func TestWildcardSubscribe(t *testing.T) {
	b := New(DefaultConfig())
	defer b.Close()

	received := make(chan Event, 1)
	sub := b.Subscribe("*", func(e Event) {
		received <- e
	})
	defer sub.Unsubscribe()

	b.Publish(Event{Source: "any", Type: "wildcard_test", Priority: 1})

	select {
	case e := <-received:
		if e.Type != "wildcard_test" {
			t.Errorf("expected wildcard_test, got %s", e.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for wildcard event")
	}
}

func TestPriorityQueue(t *testing.T) {
	b := New(DefaultConfig())
	defer b.Close()

	type receivedEvent struct {
		Type     string
		Priority int
	}

	received := make(chan receivedEvent, 10)
	sub := b.Subscribe("*", func(e Event) {
		received <- receivedEvent{Type: e.Type, Priority: e.Priority}
	})
	defer sub.Unsubscribe()

	b.Publish(Event{Source: "test", Type: "low", Priority: 1})
	b.Publish(Event{Source: "test", Type: "high", Priority: 10})

	first := <-received
	second := <-received

	if first.Priority != 10 {
		t.Errorf("expected high priority (10) first, got %d (%s)", first.Priority, first.Type)
	}
	if second.Priority != 1 {
		t.Errorf("expected low priority (1) second, got %d (%s)", second.Priority, second.Type)
	}
}

func TestUnsubscribe(t *testing.T) {
	b := New(DefaultConfig())
	defer b.Close()

	count := 0
	sub := b.Subscribe("test", func(e Event) {
		count++
	})

	b.Publish(Event{Source: "test", Type: "first", Priority: 1})
	time.Sleep(50 * time.Millisecond)

	sub.Unsubscribe()

	b.Publish(Event{Source: "test", Type: "second", Priority: 1})
	time.Sleep(50 * time.Millisecond)

	if count != 1 {
		t.Errorf("expected 1 event after unsubscribe, got %d", count)
	}
}

func TestDLQ(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SubscriberBufferSize = 1
	cfg.DLQLimit = 100
	b := New(cfg)
	defer b.Close()

	var mu sync.Mutex
	count := 0
	b.Subscribe("test", func(e Event) {
		time.Sleep(50 * time.Millisecond)
		mu.Lock()
		count++
		mu.Unlock()
	})

	for i := 0; i < 20; i++ {
		b.Publish(Event{Source: "test", Type: "flood", Priority: 1})
	}

	time.Sleep(300 * time.Millisecond)

	depth := b.DLQDepth()
	t.Logf("DLQ depth: %d, processed: %d", depth, count)
}

func TestEventTimestamp(t *testing.T) {
	b := New(DefaultConfig())
	defer b.Close()

	received := make(chan Event, 1)
	sub := b.Subscribe("test", func(e Event) {
		received <- e
	})
	defer sub.Unsubscribe()

	b.Publish(Event{Source: "test", Type: "timestamp_test", Priority: 1})

	select {
	case e := <-received:
		if e.Timestamp.IsZero() {
			t.Error("expected non-zero timestamp")
		}
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestClose(t *testing.T) {
	b := New(DefaultConfig())

	closed := make(chan struct{})
	b.Subscribe("test", func(e Event) {
		close(closed)
	})

	b.Close()

	select {
	case <-closed:
		t.Error("subscriber should not fire after close")
	default:
	}
}
