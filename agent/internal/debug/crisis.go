package debug

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type CrisisLevel int

const (
	CrisisNone     CrisisLevel = 0
	CrisisWarning  CrisisLevel = 1
	CrisisAlert    CrisisLevel = 2
	CrisisCritical CrisisLevel = 3
)

func (cl CrisisLevel) String() string {
	switch cl {
	case CrisisNone:
		return "none"
	case CrisisWarning:
		return "warning"
	case CrisisAlert:
		return "alert"
	case CrisisCritical:
		return "critical"
	default:
		return "unknown"
	}
}

type CrisisEvent struct {
	ID         string      `json:"id"`
	Level      CrisisLevel `json:"level"`
	Message    string      `json:"message"`
	Timestamp  time.Time   `json:"timestamp"`
	Resolved   bool        `json:"resolved"`
	Resolution string      `json:"resolution,omitempty"`
}

type CrisisViewer struct {
	events  []CrisisEvent
	alertFn func(level CrisisLevel, message string)
	mu      sync.Mutex
	counter int
}

func NewCrisisViewer(alertFn func(CrisisLevel, string)) *CrisisViewer {
	return &CrisisViewer{
		events:  make([]CrisisEvent, 0),
		alertFn: alertFn,
	}
}

func (cv *CrisisViewer) Report(level CrisisLevel, message string) {
	cv.mu.Lock()
	defer cv.mu.Unlock()

	cv.counter++
	event := CrisisEvent{
		ID:        fmt.Sprintf("crisis-%d", time.Now().UnixNano()),
		Level:     level,
		Message:   message,
		Timestamp: time.Now(),
		Resolved:  false,
	}

	cv.events = append(cv.events, event)

	if level >= CrisisAlert && cv.alertFn != nil {
		cv.alertFn(level, message)
	}

	if level == CrisisCritical {
		cv.triggerEmergencyRecovery(event)
	}
}

func (cv *CrisisViewer) Resolve(eventID string, resolution string) {
	cv.mu.Lock()
	defer cv.mu.Unlock()

	for i, e := range cv.events {
		if e.ID == eventID {
			cv.events[i].Resolved = true
			cv.events[i].Resolution = resolution
			return
		}
	}
}

func (cv *CrisisViewer) ActiveCrises() []CrisisEvent {
	cv.mu.Lock()
	defer cv.mu.Unlock()

	var active []CrisisEvent
	for _, e := range cv.events {
		if !e.Resolved {
			active = append(active, e)
		}
	}
	return active
}

func (cv *CrisisViewer) Summary() string {
	cv.mu.Lock()
	defer cv.mu.Unlock()

	var activeCount, warningCount, alertCount, criticalCount int
	var resolvedCount int

	for _, e := range cv.events {
		if e.Resolved {
			resolvedCount++
			continue
		}
		activeCount++
		switch e.Level {
		case CrisisWarning:
			warningCount++
		case CrisisAlert:
			alertCount++
		case CrisisCritical:
			criticalCount++
		}
	}

	var sb strings.Builder
	sb.WriteString("=== Crisis Summary ===\n")
	sb.WriteString(fmt.Sprintf("Total events: %d\n", len(cv.events)))
	sb.WriteString(fmt.Sprintf("Active: %d\n", activeCount))
	sb.WriteString(fmt.Sprintf("  Warnings: %d\n", warningCount))
	sb.WriteString(fmt.Sprintf("  Alerts: %d\n", alertCount))
	sb.WriteString(fmt.Sprintf("  Critical: %d\n", criticalCount))
	sb.WriteString(fmt.Sprintf("Resolved: %d\n", resolvedCount))
	return sb.String()
}

func (cv *CrisisViewer) triggerEmergencyRecovery(event CrisisEvent) {
	for i, e := range cv.events {
		if e.ID == event.ID {
			cv.events[i].Resolved = true
			cv.events[i].Resolution = "emergency recovery triggered"
			break
		}
	}
}

func (cv *CrisisViewer) Count() int {
	cv.mu.Lock()
	defer cv.mu.Unlock()
	return len(cv.events)
}

func (cv *CrisisViewer) Events() []CrisisEvent {
	cv.mu.Lock()
	defer cv.mu.Unlock()

	result := make([]CrisisEvent, len(cv.events))
	copy(result, cv.events)
	return result
}
