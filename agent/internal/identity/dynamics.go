package identity

import (
	"sync"
	"time"
)

type BehaviorRecord struct {
	Action     string
	Count      int
	FirstSeen  time.Time
	LastSeen   time.Time
	DaysActive int
	Contexts   []map[string]interface{}
}

type BehaviorTracker struct {
	mu        sync.Mutex
	behaviors map[string]*BehaviorRecord
}

func NewBehaviorTracker() *BehaviorTracker {
	return &BehaviorTracker{
		behaviors: make(map[string]*BehaviorRecord),
	}
}

func (bt *BehaviorTracker) Record(action string, context map[string]interface{}) {
	bt.mu.Lock()
	defer bt.mu.Unlock()

	now := time.Now()
	record, ok := bt.behaviors[action]
	if !ok {
		record = &BehaviorRecord{
			Action:    action,
			FirstSeen: now,
			Contexts:  make([]map[string]interface{}, 0),
		}
		bt.behaviors[action] = record
	}

	ctx := make(map[string]interface{})
	for k, v := range context {
		ctx[k] = v
	}
	ctx["timestamp"] = now

	record.Count++
	record.LastSeen = now
	record.DaysActive = int(now.Sub(record.FirstSeen).Hours()/24) + 1
	record.Contexts = append(record.Contexts, ctx)
	if len(record.Contexts) > 100 {
		record.Contexts = record.Contexts[len(record.Contexts)-100:]
	}
}

func (bt *BehaviorTracker) GenerateCommitments(graph *Graph) {
	bt.mu.Lock()
	defer bt.mu.Unlock()

	now := time.Now()
	weekAgo := now.Add(-7 * 24 * time.Hour)

	for action, record := range bt.behaviors {
		if record.Count < 3 {
			continue
		}

		pastFreq := float64(record.Count) / float64(record.DaysActive)

		recentCount := 0
		for _, ctx := range record.Contexts {
			if t, ok := ctx["timestamp"]; ok {
				if ts, ok := t.(time.Time); ok && ts.After(weekAgo) {
					recentCount++
				}
			}
		}
		presentFreq := float64(recentCount) / 7.0

		projectedFreq := (pastFreq + presentFreq*2) / 3

		if projectedFreq > 0.5 {
			category := "habit"
			if len(record.Contexts) > 0 {
				if cat, ok := record.Contexts[0]["category"]; ok {
					if cs, ok := cat.(string); ok {
						category = cs
					}
				}
			}

			existing := graph.Get(action)
			if existing == nil {
				graph.Add(action, "behavior_tracker", category, projectedFreq*10)
			} else {
				graph.Honor(action)
			}
		}
	}
}
