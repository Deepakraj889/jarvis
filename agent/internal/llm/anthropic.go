package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type AnthropicProvider struct {
	endpoint Endpoint
	client   *http.Client
}

func NewAnthropicProvider(ep Endpoint) *AnthropicProvider {
	return &AnthropicProvider{
		endpoint: ep,
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (p *AnthropicProvider) Name() string {
	return fmt.Sprintf("anthropic/%s", p.endpoint.Model)
}

type anthropicRequest struct {
	Model       string             `json:"model"`
	Messages    []anthropicMessage `json:"messages"`
	MaxTokens   int                `json:"max_tokens"`
	Temperature float64            `json:"temperature,omitempty"`
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicResponse struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"`
	Usage      *Usage `json:"usage"`
}

type anthropicErrorResponse struct {
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

func (p *AnthropicProvider) Complete(ctx context.Context, req Request) (*Response, error) {
	start := time.Now()

	msg := make([]anthropicMessage, len(req.Messages))
	for i, m := range req.Messages {
		msg[i] = anthropicMessage{Role: m.Role, Content: m.Content}
	}

	antReq := anthropicRequest{
		Model:       p.endpoint.Model,
		Messages:    msg,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
	}

	body, _ := json.Marshal(antReq)

	httpReq, _ := http.NewRequestWithContext(ctx, "POST",
		p.endpoint.BaseURL+"/messages",
		bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.endpoint.APIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		var errResp anthropicErrorResponse
		if json.Unmarshal(raw, &errResp) == nil && errResp.Error.Message != "" {
			return nil, fmt.Errorf("Anthropic error (%d): %s", resp.StatusCode, errResp.Error.Message)
		}
		return nil, fmt.Errorf("Anthropic error (%d): %s", resp.StatusCode, string(raw))
	}

	var antResp anthropicResponse
	if err := json.Unmarshal(raw, &antResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	content := ""
	for _, c := range antResp.Content {
		if c.Type == "text" {
			content += c.Text
		}
	}

	finishReason := antResp.StopReason
	switch finishReason {
	case "end_turn":
		finishReason = "stop"
	case "max_tokens":
		finishReason = "length"
	}

	return &Response{
		Content:      content,
		Model:        antResp.Model,
		FinishReason: finishReason,
		Usage: Usage{
			TotalTokens: antResp.Usage.TotalTokens,
		},
		Latency: time.Since(start),
	}, nil
}

func (p *AnthropicProvider) Stream(ctx context.Context, req Request) (<-chan Chunk, error) {
	ch := make(chan Chunk)
	close(ch)
	return ch, fmt.Errorf("streaming not yet implemented for Anthropic")
}
