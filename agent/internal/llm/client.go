package llm

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrNoEndpoints   = errors.New("no LLM endpoints configured")
	ErrAllFailed     = errors.New("all LLM endpoints failed")
	ErrContextLength = errors.New("context length exceeded")
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	Model          string          `json:"-"`
	Messages       []Message       `json:"messages"`
	MaxTokens      int             `json:"max_tokens,omitempty"`
	Temperature    float64         `json:"temperature,omitempty"`
	Stream         bool            `json:"-"`
	ResponseFormat *ResponseFormat `json:"response_format,omitempty"`
}

type ResponseFormat struct {
	Type string `json:"type"`
}

type Response struct {
	Content      string `json:"content"`
	Model        string `json:"model"`
	FinishReason string `json:"finish_reason"`
	Usage        Usage  `json:"usage"`
	Latency      time.Duration
}

type Chunk struct {
	Content string
	Done    bool
	Usage   *Usage
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type Provider interface {
	Complete(ctx context.Context, req Request) (*Response, error)
	Stream(ctx context.Context, req Request) (<-chan Chunk, error)
	Name() string
}

type Endpoint struct {
	Type    string
	BaseURL string
	Model   string
	APIKey  string
}

type Client struct {
	providers []Provider
	endpoints []Endpoint
	router    *Router
	cache     *Cache
}

func NewClient(endpoints []Endpoint) (*Client, error) {
	if len(endpoints) == 0 {
		return nil, ErrNoEndpoints
	}

	providers := make([]Provider, 0, len(endpoints))
	for _, ep := range endpoints {
		p, err := newProvider(ep)
		if err != nil {
			return nil, fmt.Errorf("create provider for %s: %w", ep.BaseURL, err)
		}
		providers = append(providers, p)
	}

	profiles := DiscoverEndpoints(endpoints)
	router := NewRouter(profiles)
	cache := NewCache(100)

	return &Client{
		providers: providers,
		endpoints: endpoints,
		router:    router,
		cache:     cache,
	}, nil
}

func newProvider(ep Endpoint) (Provider, error) {
	switch ep.Type {
	case "openai":
		return NewOpenAIProvider(ep), nil
	case "anthropic":
		return NewAnthropicProvider(ep), nil
	default:
		return NewOpenAIProvider(ep), nil
	}
}

func (c *Client) Complete(ctx context.Context, req Request) (*Response, error) {
	if cached, ok := c.cache.Get(req); ok {
		return cached, nil
	}

	var lastErr error
	for _, p := range c.providers {
		resp, err := p.Complete(ctx, req)
		if err != nil {
			lastErr = err
			continue
		}

		c.cache.Set(req, resp)
		return resp, nil
	}
	return nil, fmt.Errorf("%w: %v", ErrAllFailed, lastErr)
}

func (c *Client) Stream(ctx context.Context, req Request) (<-chan Chunk, error) {
	if len(c.providers) == 0 {
		return nil, ErrAllFailed
	}
	return c.providers[0].Stream(ctx, req)
}

func (c *Client) Providers() []Provider {
	return c.providers
}

func (c *Client) Router() *Router {
	return c.router
}

func (c *Client) Cache() *Cache {
	return c.cache
}

func (c *Client) SelectEndpoint(purpose string) *EndpointProfile {
	if c.router == nil {
		return nil
	}
	return c.router.Select(purpose)
}
