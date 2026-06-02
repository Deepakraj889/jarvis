package llm

import (
	"context"
	"strings"
	"time"
)

type EndpointProfile struct {
	Type       string // "fast" | "reasoning"
	Model      string
	Latency    time.Duration
	IsThinking bool   // supports extended thinking (o1, R1, Claude)
	Purpose    string // "reasoning" | "fast" | "coding"
}

func DiscoverEndpoints(endpoints []Endpoint) []EndpointProfile {
	profiles := make([]EndpointProfile, 0, len(endpoints))

	for _, ep := range endpoints {
		provider, err := newProvider(ep)
		if err != nil {
			continue
		}

		start := time.Now()
		_, err = provider.Complete(context.Background(), Request{
			Model:     ep.Model,
			Messages:  []Message{{Role: "user", Content: "Say hello"}},
			MaxTokens: 10,
		})
		latency := time.Since(start)

		profile := EndpointProfile{
			Model:   ep.Model,
			Latency: latency,
		}

		if err == nil {
			if latency < 3*time.Second {
				profile.Type = "fast"
				profile.Purpose = "fast"
			} else {
				profile.Type = "reasoning"
				profile.Purpose = "reasoning"
			}
		} else {
			profile.Type = "fast"
			profile.Purpose = "fast"
		}

		modelName := strings.ToLower(ep.Model)
		if strings.HasPrefix(modelName, "o1") ||
			strings.HasPrefix(modelName, "o3") ||
			strings.Contains(modelName, "r1") ||
			strings.Contains(modelName, "claude-3.5") ||
			strings.Contains(modelName, "claude-4") ||
			strings.Contains(modelName, "claude-sonnet-4") ||
			strings.Contains(modelName, "claude-opus-4") {
			profile.IsThinking = true
			profile.Type = "reasoning"
			profile.Purpose = "reasoning"
		}

		if strings.Contains(modelName, "coding") ||
			strings.Contains(modelName, "code") ||
			strings.Contains(modelName, "claude-sonnet-4") ||
			strings.Contains(modelName, "gpt-4") {
			profile.Purpose = "coding"
		}

		profiles = append(profiles, profile)
	}

	return profiles
}
