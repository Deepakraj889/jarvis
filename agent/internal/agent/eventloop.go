package agent

import (
	"context"
	"log"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/cognition"
	"github.com/Deepakraj889/jarvis/agent/internal/communication"
	"github.com/Deepakraj889/jarvis/agent/internal/debug"
	"github.com/Deepakraj889/jarvis/agent/internal/drive"
	"github.com/Deepakraj889/jarvis/agent/internal/eventbus"
)

func (a *Agent) Run(ctx context.Context) error {
	defer a.metaTick.Stop()

	a.Drive.Start()
	defer a.Drive.Stop()

	a.Queue.Start(func(msg communication.Message) {
		evt := eventbus.Event{
			Source:    "queue",
			Type:      "notification",
			Timestamp: time.Now(),
			Payload:   msg,
		}
		select {
		case a.internalEvents <- evt:
		default:
			log.Println("internal event buffer full, dropping queue message")
		}
	})
	defer a.Queue.Stop()

	busSub := a.Bus.Subscribe("*", func(evt eventbus.Event) {
		select {
		case a.externalEvents <- evt:
		default:
			log.Println("external event buffer full, dropping bus event")
		}
	})
	defer busSub.Unsubscribe()

	driveSub := a.Bus.Subscribe("drive", func(evt eventbus.Event) {
		select {
		case a.internalEvents <- evt:
		default:
		}
	})
	defer driveSub.Unsubscribe()

	healthTicker := time.NewTicker(30 * time.Second)
	defer healthTicker.Stop()

	for {
		select {
		case event := <-a.externalEvents:
			a.idleSince = time.Now()
			a.processEvent(event)

		case event := <-a.internalEvents:
			a.idleSince = time.Now()
			a.processEvent(event)

		case <-a.metaTick.C:
			if time.Since(a.idleSince) > 5*time.Minute {
				log.Println("idle for >5min, running meta-cognition")
				a.metaCognize()
			}

		case <-healthTicker.C:
			report := a.Health.Check()
			log.Printf("[health] pool=%s immune=%s storage=%v",
				report.GenePoolHealth, report.ImmuneStatus, report.StorageOK)

		case <-ctx.Done():
			return nil
		}
	}
}

func (a *Agent) processEvent(event eventbus.Event) {
	a.Debug.Record(debug.EventRecord{
		Type:      event.Type,
		Source:    event.Source,
		Detail:    "processing event",
		Timestamp: time.Now(),
	})

	switch event.Source {
	case "drive":
		a.handleDriveEvent(event)
	case "queue":
		a.handleQueueEvent(event)
	case "user", "sensor":
		a.handleExternalEvent(event)
	default:
		a.handleExternalEvent(event)
	}
}

func (a *Agent) handleDriveEvent(event eventbus.Event) {
	driveEvent, ok := event.Payload.(drive.DriveEvent)
	if !ok {
		log.Printf("unexpected drive event payload type")
		return
	}
	log.Printf("[drive] processing concern: %s (priority %.1f)", driveEvent.Description, driveEvent.Priority)
}

func (a *Agent) handleQueueEvent(event eventbus.Event) {
	msg, ok := event.Payload.(communication.Message)
	if !ok {
		log.Printf("unexpected queue event payload type")
		return
	}
	log.Printf("[queue] delivering message: %s", msg.Text)
}

func (a *Agent) handleExternalEvent(event eventbus.Event) {
	ctx := context.Background()
	req := cognition.ThinkingRequest{
		Purpose:  event.Type,
		Context:  "processing external event",
		Budget:   1024,
		Endpoint: event.Source,
	}
	result, err := a.Thinker.Think(ctx, req)
	if err != nil {
		log.Printf("[event] think error: %v", err)
		return
	}
	log.Printf("[event] decision: %s (confidence %.2f)", result.Decision, result.Confidence)
}
