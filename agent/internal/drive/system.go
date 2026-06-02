package drive

import (
	"context"
	"sync"
	"time"
)

type Concern struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Description string                 `json:"description"`
	Priority    float64                `json:"priority"`
	LastChecked time.Time              `json:"last_checked"`
	Interval    time.Duration          `json:"interval"`
	Params      map[string]interface{} `json:"params,omitempty"`
	Active      bool                   `json:"active"`
}

type DriveEvent struct {
	ConcernID   string
	Type        string
	Description string
	Priority    float64
	Timestamp   time.Time
}

type System struct {
	mu       sync.RWMutex
	concerns []*Concern
	listener chan DriveEvent
	ticker   *time.Ticker
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

func New() *System {
	ctx, cancel := context.WithCancel(context.Background())
	s := &System{
		concerns: make([]*Concern, 0),
		listener: make(chan DriveEvent, 100),
		ctx:      ctx,
		cancel:   cancel,
		ticker:   time.NewTicker(10 * time.Second),
	}
	return s
}

func (s *System) Start() {
	s.wg.Add(1)
	go s.run()
}

func (s *System) Stop() {
	s.cancel()
	s.wg.Wait()
}

func (s *System) Register(concern *Concern) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if concern.ID == "" {
		concern.ID = concern.Description
	}
	concern.Active = true
	s.concerns = append(s.concerns, concern)
}

func (s *System) Unregister(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, c := range s.concerns {
		if c.ID == id {
			c.Active = false
			return
		}
	}
}

func (s *System) Events() <-chan DriveEvent {
	return s.listener
}

func (s *System) List() []*Concern {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Concern, 0, len(s.concerns))
	for _, c := range s.concerns {
		if c.Active {
			result = append(result, c)
		}
	}
	return result
}

func (s *System) run() {
	defer s.wg.Done()
	defer s.ticker.Stop()

	for {
		select {
		case <-s.ticker.C:
			s.evaluate()
		case <-s.ctx.Done():
			return
		}
	}
}

func (s *System) evaluate() {
	s.mu.RLock()
	concerns := make([]*Concern, len(s.concerns))
	copy(concerns, s.concerns)
	s.mu.RUnlock()

	now := time.Now()
	for _, c := range concerns {
		if !c.Active {
			continue
		}

		if now.Sub(c.LastChecked) >= c.Interval {
			s.mu.Lock()
			c.LastChecked = now
			s.mu.Unlock()

			event := DriveEvent{
				ConcernID:   c.ID,
				Type:        c.Type,
				Description: c.Description,
				Priority:    c.Priority,
				Timestamp:   now,
			}

			select {
			case s.listener <- event:
			default:
			}
		}
	}
}

func (s *System) AddSeedConcerns() {
	s.Register(&Concern{
		Type:        "periodic",
		Description: "Check if user is active",
		Priority:    5,
		Interval:    5 * time.Minute,
	})

	s.Register(&Concern{
		Type:        "curiosity",
		Description: "Review recent decisions for patterns",
		Priority:    3,
		Interval:    30 * time.Minute,
	})

	s.Register(&Concern{
		Type:        "maintenance",
		Description: "Check memory usage and health",
		Priority:    4,
		Interval:    15 * time.Minute,
	})

	s.Register(&Concern{
		Type:        "goal",
		Description: "Review commitment consistency",
		Priority:    6,
		Interval:    1 * time.Hour,
	})

	s.Register(&Concern{
		Type:        "curiosity",
		Description: "Explore unused tools and capabilities",
		Priority:    2,
		Interval:    2 * time.Hour,
	})
}

func (s *System) SetTickInterval(d time.Duration) {
	s.ticker.Reset(d)
}
