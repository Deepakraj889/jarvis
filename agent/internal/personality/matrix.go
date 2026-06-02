package personality

import (
	"math"
	"sync"
	"time"
)

type Matrix struct {
	mu          sync.RWMutex
	dimensions  map[string]float64
	lastUpdated time.Time
	userName    string
}

type Context struct {
	Hour    int
	Minute  int
	Weekday time.Weekday
	Topic   string
	Urgent  bool
	Error   bool
}

func New(userName string) *Matrix {
	m := &Matrix{
		dimensions:  defaultDimensions(),
		userName:    userName,
		lastUpdated: time.Now(),
	}
	return m
}

func defaultDimensions() map[string]float64 {
	return map[string]float64{
		"formality":     0.5,
		"conciseness":   0.7,
		"enthusiasm":    0.6,
		"patience":      0.8,
		"proactivity":   0.6,
		"humor":         0.3,
		"empathy":       0.7,
		"assertiveness": 0.5,
		"curiosity":     0.6,
		"caution":       0.5,
	}
}

func (m *Matrix) Modulate(ctx Context) map[string]float64 {
	m.mu.RLock()
	base := make(map[string]float64, len(m.dimensions))
	for k, v := range m.dimensions {
		base[k] = v
	}
	m.mu.RUnlock()

	modulated := make(map[string]float64, len(base))
	for k, v := range base {
		modulated[k] = v
	}

	if ctx.Hour < 8 || ctx.Hour > 22 {
		modulated["enthusiasm"] = clamp(modulated["enthusiasm"]*0.7, 0, 1)
		modulated["formality"] = clamp(modulated["formality"]*0.8, 0, 1)
		modulated["conciseness"] = clamp(modulated["conciseness"]*1.2, 0, 1)
	}

	if ctx.Hour >= 8 && ctx.Hour <= 10 {
		modulated["enthusiasm"] = clamp(modulated["enthusiasm"]*1.2, 0, 1)
		modulated["proactivity"] = clamp(modulated["proactivity"]*1.1, 0, 1)
	}

	if ctx.Urgent {
		modulated["conciseness"] = clamp(modulated["conciseness"]*1.3, 0, 1)
		modulated["formality"] = clamp(modulated["formality"]*0.7, 0, 1)
		modulated["humor"] = clamp(modulated["humor"]*0.3, 0, 1)
		modulated["assertiveness"] = clamp(modulated["assertiveness"]*1.3, 0, 1)
	}

	if ctx.Error {
		modulated["empathy"] = clamp(modulated["empathy"]*1.2, 0, 1)
		modulated["patience"] = clamp(modulated["patience"]*1.1, 0, 1)
		modulated["enthusiasm"] = clamp(modulated["enthusiasm"]*0.8, 0, 1)
	}

	if ctx.Weekday == time.Saturday || ctx.Weekday == time.Sunday {
		modulated["formality"] = clamp(modulated["formality"]*0.7, 0, 1)
		modulated["humor"] = clamp(modulated["humor"]*1.3, 0, 1)
	}

	return modulated
}

func (m *Matrix) Adjust(dimension string, delta float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	current, exists := m.dimensions[dimension]
	if !exists {
		return
	}

	m.dimensions[dimension] = clamp(current+delta, 0.05, 0.95)
}

func (m *Matrix) Get(dimension string) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.dimensions[dimension]
}

func (m *Matrix) GetAll() map[string]float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]float64, len(m.dimensions))
	for k, v := range m.dimensions {
		result[k] = math.Round(v*100) / 100
	}
	return result
}

func (m *Matrix) String(ctx Context) string {
	traits := m.Modulate(ctx)
	s := ""
	if traits["formality"] > 0.7 {
		s += "formal "
	} else if traits["formality"] < 0.3 {
		s += "casual "
	}
	if traits["enthusiasm"] > 0.7 {
		s += "enthusiastic "
	}
	if traits["humor"] > 0.6 {
		s += "playful "
	}
	if traits["conciseness"] > 0.7 {
		s += "brief "
	}
	if traits["proactivity"] > 0.7 {
		s += "proactive "
	}
	if s == "" {
		s = "neutral"
	}
	return s
}

func clamp(val, min, max float64) float64 {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}
