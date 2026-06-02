package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OpenAIProvider struct {
	endpoint Endpoint
	client   *http.Client
}

func NewOpenAIProvider(ep Endpoint) *OpenAIProvider {
	return &OpenAIProvider{
		endpoint: ep,
		client: &http.Client{
			Timeout: 120 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:    5,
				IdleConnTimeout: 30 * time.Second,
			},
		},
	}
}

func (p *OpenAIProvider) Name() string {
	return fmt.Sprintf("openai/%s", p.endpoint.Model)
}

type openAIRequest struct {
	Model           string          `json:"model"`
	Messages        []openAIMessage `json:"messages"`
	MaxTokens       int             `json:"max_tokens,omitempty"`
	Temperature     float64         `json:"temperature,omitempty"`
	Stream          bool            `json:"stream,omitempty"`
	ReasoningEffort string          `json:"reasoning_effort,omitempty"`
	ResponseFormat  *struct {
		Type string `json:"type"`
	} `json:"response_format,omitempty"`
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIResponse struct {
	ID      string         `json:"id"`
	Object  string         `json:"object"`
	Model   string         `json:"model"`
	Choices []openAIChoice `json:"choices"`
	Usage   *Usage         `json:"usage"`
}

type openAIChoice struct {
	Index        int           `json:"index"`
	Message      openAIMessage `json:"message"`
	FinishReason string        `json:"finish_reason"`
}

type openAIErrorResponse struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error"`
}

func isReasoningModel(model string) bool {
	modelLower := strings.ToLower(model)
	return strings.HasPrefix(modelLower, "o1") || strings.HasPrefix(modelLower, "o3")
}

func (p *OpenAIProvider) Complete(ctx context.Context, req Request) (*Response, error) {
	start := time.Now()

	oaiReq := openAIRequest{
		Model:  p.endpoint.Model,
		Stream: false,
	}

	if isReasoningModel(p.endpoint.Model) {
		oaiReq.MaxTokens = 16384
		if req.MaxTokens > 0 {
			oaiReq.MaxTokens = req.MaxTokens
		}
		if req.Temperature > 0 {
			oaiReq.ReasoningEffort = "medium"
		}
	} else {
		oaiReq.MaxTokens = req.MaxTokens
		oaiReq.Temperature = req.Temperature
	}

	if req.ResponseFormat != nil {
		oaiReq.ResponseFormat = &struct {
			Type string `json:"type"`
		}{Type: req.ResponseFormat.Type}
	}

	for _, m := range req.Messages {
		oaiReq.Messages = append(oaiReq.Messages, openAIMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	body, err := json.Marshal(oaiReq)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		p.endpoint.BaseURL+"/chat/completions",
		bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.endpoint.APIKey)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != 200 {
		var errResp openAIErrorResponse
		if json.Unmarshal(raw, &errResp) == nil && errResp.Error.Message != "" {
			return nil, fmt.Errorf("API error (%d): %s", resp.StatusCode, errResp.Error.Message)
		}
		return nil, fmt.Errorf("API error (%d): %s", resp.StatusCode, string(raw))
	}

	var oaiResp openAIResponse
	if err := json.Unmarshal(raw, &oaiResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	if len(oaiResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	latency := time.Since(start)
	return &Response{
		Content:      oaiResp.Choices[0].Message.Content,
		Model:        oaiResp.Model,
		FinishReason: oaiResp.Choices[0].FinishReason,
		Latency:      latency,
	}, nil
}

func (p *OpenAIProvider) Stream(ctx context.Context, req Request) (<-chan Chunk, error) {
	ch := make(chan Chunk)

	oaiReq := openAIRequest{
		Model:    p.endpoint.Model,
		Messages: make([]openAIMessage, len(req.Messages)),
		Stream:   true,
	}

	if isReasoningModel(p.endpoint.Model) {
		oaiReq.MaxTokens = 16384
		if req.MaxTokens > 0 {
			oaiReq.MaxTokens = req.MaxTokens
		}
		if req.Temperature > 0 {
			oaiReq.ReasoningEffort = "medium"
		}
	} else {
		oaiReq.MaxTokens = req.MaxTokens
		oaiReq.Temperature = req.Temperature
	}

	for i, m := range req.Messages {
		oaiReq.Messages[i] = openAIMessage{Role: m.Role, Content: m.Content}
	}

	body, _ := json.Marshal(oaiReq)

	go func() {
		defer close(ch)

		httpReq, _ := http.NewRequestWithContext(ctx, "POST",
			p.endpoint.BaseURL+"/chat/completions",
			bytes.NewReader(body))
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+p.endpoint.APIKey)

		resp, err := p.client.Do(httpReq)
		if err != nil {
			return
		}
		defer resp.Body.Close()

		dec := json.NewDecoder(resp.Body)
		for {
			var event struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
					FinishReason string `json:"finish_reason"`
				} `json:"choices"`
			}

			if err := dec.Decode(&event); err != nil {
				return
			}

			for _, c := range event.Choices {
				ch <- Chunk{
					Content: c.Delta.Content,
					Done:    c.FinishReason != "",
				}
			}
		}
	}()

	return ch, nil
}
