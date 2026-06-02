package cognition

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"
)

type Perspective string

const (
	PerspectiveStandard  Perspective = "standard"
	PerspectiveSkeptic   Perspective = "skeptic"
	PerspectiveCreative  Perspective = "creative"
	PerspectiveHindsight Perspective = "hindsight"
)

type Disagreement struct {
	Perspectives []Perspective `json:"perspectives"`
	Topic        string        `json:"topic"`
	Description  string        `json:"description"`
}

type Ensemble struct {
	mu           sync.Mutex
	perspectives []Perspective
	thinker      ThinkerInterface
}

func NewEnsemble(thinker ThinkerInterface) *Ensemble {
	return &Ensemble{
		perspectives: []Perspective{
			PerspectiveStandard,
			PerspectiveSkeptic,
			PerspectiveCreative,
		},
		thinker: thinker,
	}
}

func (e *Ensemble) Execute(ctx context.Context, problem string) (*ThinkingResult, []Disagreement, error) {
	type perspectiveResult struct {
		perspective Perspective
		result      *ThinkingResult
		err         error
	}

	var wg sync.WaitGroup
	results := make(chan perspectiveResult, len(e.perspectives))

	prompts := map[Perspective]string{
		PerspectiveStandard:  fmt.Sprintf("Analyze this problem carefully:\n\n%s", problem),
		PerspectiveSkeptic:   fmt.Sprintf("Critically examine this problem and find flaws:\n\n%s", problem),
		PerspectiveCreative:  fmt.Sprintf("Think of an unconventional approach to:\n\n%s", problem),
		PerspectiveHindsight: fmt.Sprintf("What would we learn from failures related to:\n\n%s", problem),
	}

	perspectives := e.perspectives
	for _, p := range perspectives {
		prompt, ok := prompts[p]
		if !ok {
			prompt = prompts[PerspectiveStandard]
		}

		wg.Add(1)
		go func(pers Perspective, prompt string) {
			defer wg.Done()

			req := ThinkingRequest{
				Purpose: string(pers),
				Context: prompt,
				Budget:  512,
			}

			result, err := e.thinker.Think(ctx, req)
			results <- perspectiveResult{perspective: pers, result: result, err: err}
		}(p, prompt)
	}

	wg.Wait()
	close(results)

	var decisions []perspectiveResult
	for r := range results {
		decisions = append(decisions, r)
	}

	var disagreements []Disagreement
	consensus := ""
	agreementCount := 0

	for i, a := range decisions {
		if a.err != nil || a.result == nil {
			continue
		}
		for j := i + 1; j < len(decisions); j++ {
			b := decisions[j]
			if b.err != nil || b.result == nil {
				continue
			}
			if stringsSimilar(a.result.Decision, b.result.Decision) < 0.3 {
				disagreements = append(disagreements, Disagreement{
					Perspectives: []Perspective{a.perspective, b.perspective},
					Topic:        "decision",
					Description:  fmt.Sprintf("Divergence between %s and %s", a.perspective, b.perspective),
				})
			}
		}

		if i == 0 {
			consensus = a.result.Decision
			agreementCount = 1
		} else if stringsSimilar(a.result.Decision, consensus) > 0.5 {
			agreementCount++
		}
	}

	confidence := float64(agreementCount) / float64(len(decisions))
	if len(decisions) == 0 {
		return nil, nil, fmt.Errorf("no decisions from ensemble")
	}

	return &ThinkingResult{
		Decision:   consensus,
		Reasoning:  fmt.Sprintf("Ensemble of %d perspectives with %.0f%% agreement", len(decisions), confidence*100),
		Confidence: confidence,
		Latency:    time.Since(time.Now()),
	}, disagreements, nil
}

func stringsSimilar(a, b string) float64 {
	if a == b {
		return 1.0
	}

	maxLen := len(a)
	if len(b) > maxLen {
		maxLen = len(b)
	}
	if maxLen == 0 {
		return 1.0
	}

	common := 0
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	for i := 0; i < minLen; i++ {
		if a[i] == b[i] {
			common++
		}
	}

	return float64(common) / float64(maxLen)
}

func (e *Ensemble) SetPerspectives(perspectives []Perspective) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.perspectives = perspectives
}

func (e *Ensemble) Aggregate(decisions []string) string {
	if len(decisions) == 0 {
		return ""
	}

	freq := make(map[string]int)
	maxFreq := 0
	winner := decisions[0]

	for _, d := range decisions {
		freq[d]++
		if freq[d] > maxFreq {
			maxFreq = freq[d]
			winner = d
		}
	}

	return winner
}

func (e *Ensemble) ConfidenceScore(agreement float64, perspectiveCount int) float64 {
	if perspectiveCount == 0 {
		return 0
	}
	return math.Min(1.0, agreement*0.7+float64(perspectiveCount)/10.0*0.3)
}
