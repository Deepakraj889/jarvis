package cognition

import (
	"context"
	"fmt"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/llm"
)

type ThinkerInterface interface {
	Think(ctx context.Context, req ThinkingRequest) (*ThinkingResult, error)
}

type ThinkingRequest struct {
	Purpose  string
	Context  string
	Budget   int
	Endpoint string
}

type ThinkingResult struct {
	Decision   string
	Reasoning  string
	Confidence float64
	TokensUsed int
	Latency    time.Duration
}

type Thinker struct {
	client *llm.Client
}

func NewThinker(client *llm.Client) *Thinker {
	return &Thinker{client: client}
}

func (t *Thinker) Think(ctx context.Context, req ThinkingRequest) (*ThinkingResult, error) {
	maxTokens := req.Budget
	if maxTokens <= 0 {
		maxTokens = 1024
	}

	prompt := fmt.Sprintf(`You are Jarvis, an autonomous AI agent.

Purpose: %s

Context:
%s

Respond with your decision and reasoning. Be concise.`, req.Purpose, req.Context)

	llmReq := llm.Request{
		Messages: []llm.Message{
			{Role: "system", Content: "You are a concise, helpful AI assistant. Think step by step."},
			{Role: "user", Content: prompt},
		},
		MaxTokens:   maxTokens,
		Temperature: 0.7,
	}

	resp, err := t.client.Complete(ctx, llmReq)
	if err != nil {
		return nil, fmt.Errorf("llm complete: %w", err)
	}

	tokensUsed := 0
	if resp.Usage.TotalTokens > 0 {
		tokensUsed = resp.Usage.TotalTokens
	}

	return &ThinkingResult{
		Decision:   resp.Content,
		Reasoning:  resp.Content,
		Confidence: 0.8,
		TokensUsed: tokensUsed,
		Latency:    resp.Latency,
	}, nil
}

func (t *Thinker) ThinkWithSchema(ctx context.Context, req ThinkingRequest, schema interface{}) (*ThinkingResult, error) {
	maxTokens := req.Budget
	if maxTokens <= 0 {
		maxTokens = 1024
	}

	prompt := fmt.Sprintf(`You are Jarvis, an autonomous AI agent.

Purpose: %s

Context:
%s

Respond with valid JSON matching the expected schema.`, req.Purpose, req.Context)

	llmReq := llm.Request{
		Messages: []llm.Message{
			{Role: "system", Content: "You are a precise AI assistant. Always respond with valid JSON."},
			{Role: "user", Content: prompt},
		},
		MaxTokens:      maxTokens,
		Temperature:    0.3,
		ResponseFormat: &llm.ResponseFormat{Type: "json_object"},
	}

	_ = schema

	resp, err := t.client.Complete(ctx, llmReq)
	if err != nil {
		return nil, fmt.Errorf("llm complete: %w", err)
	}

	return &ThinkingResult{
		Decision:   resp.Content,
		Reasoning:  resp.Content,
		Confidence: 0.9,
		TokensUsed: resp.Usage.TotalTokens,
		Latency:    resp.Latency,
	}, nil
}

type NullThinker struct{}

func NewNullThinker() *NullThinker {
	return &NullThinker{}
}

func (n *NullThinker) Think(_ context.Context, req ThinkingRequest) (*ThinkingResult, error) {
	return &ThinkingResult{
		Decision:   fmt.Sprintf("[null-thinker] would think about: %s", req.Purpose),
		Reasoning:  "no LLM configured",
		Confidence: 0.0,
		TokensUsed: 0,
		Latency:    0,
	}, nil
}

func (n *NullThinker) ThinkWithSchema(_ context.Context, req ThinkingRequest, _ interface{}) (*ThinkingResult, error) {
	return n.Think(context.Background(), req)
}

func AdaptiveBudget(context string, toolCount int, ambiguity float64, baseBudget int) int {
	complexity := float64(len(context))/100.0*0.3 + float64(toolCount)*0.2 + ambiguity*0.5
	budget := float64(baseBudget) * (1.0 + complexity)
	if budget > 32000 {
		budget = 32000
	}
	return int(budget)
}
