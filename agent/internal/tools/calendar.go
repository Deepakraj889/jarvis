package tools

import (
	"context"
	"fmt"
	"time"
)

type CalendarQueryTool struct{}

func NewCalendarQueryTool() Tool {
	return &CalendarQueryTool{}
}

func (t *CalendarQueryTool) Name() string {
	return "calendar_query"
}

func (t *CalendarQueryTool) Description() string {
	return "Query calendar events within a date range (mock implementation)"
}

func (t *CalendarQueryTool) PermissionLevel() int {
	return 0
}

func (t *CalendarQueryTool) Timeout() time.Duration {
	return 10 * time.Second
}

func (t *CalendarQueryTool) Execute(ctx context.Context, input map[string]interface{}) (*Result, error) {
	startStr, _ := input["start"].(string)
	endStr, _ := input["end"].(string)

	start := time.Now()
	end := start.Add(24 * time.Hour)

	if startStr != "" {
		if parsed, err := time.Parse(time.RFC3339, startStr); err == nil {
			start = parsed
		}
	}
	if endStr != "" {
		if parsed, err := time.Parse(time.RFC3339, endStr); err == nil {
			end = parsed
		}
	}

	events := []map[string]interface{}{
		{
			"id":          "mock-001",
			"title":       "Sample Event",
			"start":       start.Format(time.RFC3339),
			"end":         end.Format(time.RFC3339),
			"description": "This is a mock calendar event (no CalDAV integration)",
		},
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"start":  start.Format(time.RFC3339),
		"end":    end.Format(time.RFC3339),
		"count":  len(events),
		"events": events,
		"notice": fmt.Sprintf("Calendar query returned %d mock event(s). CalDAV not yet integrated.", len(events)),
	}}, nil
}
