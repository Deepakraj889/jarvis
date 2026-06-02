package sensors

import (
	"context"
	"testing"
	"time"
)

func TestNewIMAPSensor(t *testing.T) {
	s := NewIMAPSensor(IMAPConfig{
		Host:          "imap.example.com",
		Port:          993,
		Username:      "test",
		Password:      "pass",
		CheckInterval: time.Minute,
	})
	if s == nil {
		t.Fatal("expected IMAP sensor")
	}
}

func TestIMAPSensorStartStop(t *testing.T) {
	s := NewIMAPSensor(IMAPConfig{
		Host:          "localhost",
		Port:          993,
		Username:      "test",
		Password:      "pass",
		CheckInterval: time.Hour,
	})

	ctx, cancel := context.WithCancel(context.Background())
	eventCh := make(chan SensorEvent, 10)

	go s.Start(ctx, eventCh)

	time.Sleep(50 * time.Millisecond)
	cancel()
	time.Sleep(50 * time.Millisecond)

	t.Log("IMAP sensor started and stopped without panic")
}

func TestNewFileWatcher(t *testing.T) {
	fw := NewFileWatcher([]string{"."})
	if fw == nil {
		t.Fatal("expected file watcher")
	}
}

func TestFileWatcherStartStop(t *testing.T) {
	fw := NewFileWatcher([]string{"."})

	ctx, cancel := context.WithCancel(context.Background())
	eventCh := make(chan SensorEvent, 10)

	go fw.Start(ctx, eventCh)

	time.Sleep(50 * time.Millisecond)
	cancel()
	time.Sleep(50 * time.Millisecond)

	t.Log("File watcher started and stopped without panic")
}

func TestNewTimeSensor(t *testing.T) {
	ts := NewTimeSensor()
	if ts == nil {
		t.Fatal("expected time sensor")
	}
}

func TestTimeSensorStartStop(t *testing.T) {
	ts := NewTimeSensor()

	ctx, cancel := context.WithCancel(context.Background())
	eventCh := make(chan SensorEvent, 10)

	go ts.Start(ctx, eventCh)

	time.Sleep(50 * time.Millisecond)
	cancel()
	time.Sleep(50 * time.Millisecond)

	t.Log("Time sensor started and stopped without panic")
}

func TestSensorEventCreation(t *testing.T) {
	evt := SensorEvent{
		Source:    "test",
		Type:      "event",
		Data:      map[string]interface{}{"key": "value"},
		Timestamp: time.Now(),
	}

	if evt.Source != "test" {
		t.Errorf("expected test, got %s", evt.Source)
	}
	if evt.Data["key"] != "value" {
		t.Errorf("expected value, got %v", evt.Data["key"])
	}
	if evt.Timestamp.IsZero() {
		t.Error("expected non-zero timestamp")
	}
}

func TestFileWatcherEmptyPaths(t *testing.T) {
	fw := NewFileWatcher(nil)
	if fw == nil {
		t.Fatal("expected file watcher even with nil paths")
	}
}

func TestIMAPSensorConfig(t *testing.T) {
	cfg := IMAPConfig{
		Host:          "imap.gmail.com",
		Port:          993,
		Username:      "user@gmail.com",
		Password:      "app-password",
		CheckInterval: 5 * time.Minute,
	}

	if cfg.Port != 993 {
		t.Errorf("expected port 993, got %d", cfg.Port)
	}
	if cfg.CheckInterval != 5*time.Minute {
		t.Errorf("expected 5min interval, got %v", cfg.CheckInterval)
	}
}
