package sensors

import (
	"context"
	"sync"
	"time"
)

type TimeSensor struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

func NewTimeSensor() *TimeSensor {
	return &TimeSensor{
		done: make(chan struct{}),
	}
}

func (ts *TimeSensor) Start(ctx context.Context, eventCh chan<- SensorEvent) {
	ctx, cancel := context.WithCancel(ctx)
	ts.mu.Lock()
	ts.cancel = cancel
	ts.mu.Unlock()

	defer close(ts.done)

	hourlyTicker := time.NewTicker(1 * time.Hour)
	defer hourlyTicker.Stop()

	dailyTicker := time.NewTicker(24 * time.Hour)
	defer dailyTicker.Stop()

	ts.fireEvent(eventCh, "time_started", map[string]interface{}{
		"time": time.Now().Format(time.RFC3339),
	})

	for {
		select {
		case <-ctx.Done():
			return

		case t := <-hourlyTicker.C:
			ts.fireEvent(eventCh, "hourly_tick", map[string]interface{}{
				"hour": t.Hour(),
				"time": t.Format(time.RFC3339),
			})

		case t := <-dailyTicker.C:
			ts.fireEvent(eventCh, "daily_summary", map[string]interface{}{
				"date": t.Format("2006-01-02"),
				"time": t.Format(time.RFC3339),
			})
		}
	}
}

func (ts *TimeSensor) Stop() {
	ts.mu.Lock()
	if ts.cancel != nil {
		ts.cancel()
	}
	ts.mu.Unlock()
	<-ts.done
}

func (ts *TimeSensor) fireEvent(eventCh chan<- SensorEvent, eventType string, data map[string]interface{}) {
	select {
	case eventCh <- SensorEvent{
		Source:    "time",
		Type:      eventType,
		Data:      data,
		Timestamp: time.Now(),
	}:
	default:
	}
}
