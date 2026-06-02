package sensors

import (
	"context"
	"time"
)

type SensorEvent struct {
	Source    string                 `json:"source"`
	Type      string                 `json:"type"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

type Sensor interface {
	Start(ctx context.Context, eventCh chan<- SensorEvent)
	Stop()
}
