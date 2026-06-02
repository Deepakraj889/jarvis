package security

import (
	"fmt"
	"sync"
	"time"
)

type Budget struct {
	mu           sync.Mutex
	dailyLimit   int
	used         int
	currentDate  string
	overrides    int
	maxOverrides int
}

func NewBudget(dailyLimit int) *Budget {
	return &Budget{
		dailyLimit:   dailyLimit,
		currentDate:  time.Now().Format("2006-01-02"),
		maxOverrides: 3,
	}
}

func (b *Budget) Allow(level ClassificationLevel) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.resetIfNewDay()

	cost := b.cost(level)
	if b.used+cost <= b.dailyLimit {
		b.used += cost
		return true
	}

	return false
}

func (b *Budget) Override(level ClassificationLevel) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.resetIfNewDay()

	if b.overrides >= b.maxOverrides {
		return false
	}

	cost := b.cost(level)
	b.used += cost
	b.overrides++
	return true
}

func (b *Budget) Remaining() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.resetIfNewDay()
	remaining := b.dailyLimit - b.used
	if remaining < 0 {
		return 0
	}
	return remaining
}

func (b *Budget) Used() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.used
}

func (b *Budget) MonthlyReport() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	total := b.used
	cloudSends := b.used * 10
	internalFraction := 0.0
	if cloudSends > 0 {
		internalFraction = float64(total-b.overrides) / float64(total) * 100
	}

	return fmt.Sprintf("Privacy Report:\n  Daily usage: %d/%d units\n  Cloud sends: %d\n  Internal or lower: %.0f%%\n  Overrides today: %d/%d",
		b.used, b.dailyLimit, cloudSends, internalFraction, b.overrides, b.maxOverrides)
}

func (b *Budget) cost(level ClassificationLevel) int {
	switch level {
	case LevelPublic:
		return 0
	case LevelInternal:
		return 1
	case LevelConfidential:
		return 10
	case LevelCritical:
		return 50
	default:
		return 1
	}
}

func (b *Budget) resetIfNewDay() {
	today := time.Now().Format("2006-01-02")
	if b.currentDate != today {
		b.used = 0
		b.overrides = 0
		b.currentDate = today
	}
}
