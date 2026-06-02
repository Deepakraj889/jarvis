package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDiscoveryProfiles(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"choices":[{"message":{"content":"hello"},"finish_reason":"stop"}]}`))
	}))
	defer server.Close()

	endpoints := []Endpoint{
		{Type: "openai", BaseURL: server.URL, Model: "gpt-4o-mini", APIKey: "test"},
		{Type: "openai", BaseURL: server.URL, Model: "o1-preview", APIKey: "test"},
	}

	profiles := DiscoverEndpoints(endpoints)
	if len(profiles) == 0 {
		t.Fatal("expected profiles")
	}

	for _, p := range profiles {
		if p.Model == "o1-preview" && !p.IsThinking {
			t.Errorf("expected o1-preview to be thinking model")
		}
		if p.Model == "o1-preview" && p.Type != "reasoning" {
			t.Errorf("expected o1-preview to be reasoning type")
		}
	}
}

func TestRouterSelection(t *testing.T) {
	profiles := []EndpointProfile{
		{Type: "fast", Model: "gpt-4o-mini", Latency: 500 * time.Millisecond, Purpose: "fast"},
		{Type: "reasoning", Model: "o1-preview", Latency: 5 * time.Second, IsThinking: true, Purpose: "reasoning"},
		{Type: "fast", Model: "gpt-4o", Latency: 1 * time.Second, Purpose: "coding"},
	}

	r := NewRouter(profiles)

	sel := r.Select("fast")
	if sel == nil || sel.Model != "gpt-4o-mini" {
		t.Errorf("expected fast endpoint gpt-4o-mini, got %v", sel)
	}

	sel = r.Select("reasoning")
	if sel == nil || sel.Model != "o1-preview" {
		t.Errorf("expected reasoning endpoint o1-preview, got %v", sel)
	}

	sel = r.Select("coding")
	if sel == nil {
		t.Fatal("expected coding endpoint")
	}
}

func TestCacheHitMiss(t *testing.T) {
	c := NewCache(10)

	req := Request{
		Model:       "test-model",
		Messages:    []Message{{Role: "user", Content: "hello"}},
		MaxTokens:   100,
		Temperature: 0.7,
	}

	_, ok := c.Get(req)
	if ok {
		t.Error("expected cache miss on empty cache")
	}

	resp := &Response{
		Content: "world",
		Model:   "test-model",
		Usage:   Usage{TotalTokens: 50},
	}
	c.Set(req, resp)

	cached, ok := c.Get(req)
	if !ok {
		t.Fatal("expected cache hit")
	}
	if cached.Content != "world" {
		t.Errorf("expected cached content 'world', got '%s'", cached.Content)
	}
}

func TestCacheInvalidate(t *testing.T) {
	c := NewCache(10)

	req1 := Request{
		Model:       "model-a",
		Messages:    []Message{{Role: "user", Content: "hi"}},
		MaxTokens:   100,
		Temperature: 0.7,
	}
	req2 := Request{
		Model:       "model-b",
		Messages:    []Message{{Role: "user", Content: "hi"}},
		MaxTokens:   100,
		Temperature: 0.7,
	}

	c.Set(req1, &Response{Content: "a", Model: "model-a"})
	c.Set(req2, &Response{Content: "b", Model: "model-b"})

	c.Invalidate("model-a")

	_, ok := c.Get(req1)
	if ok {
		t.Error("expected model-a cache to be invalidated")
	}

	_, ok = c.Get(req2)
	if !ok {
		t.Error("expected model-b cache to remain")
	}
}

func TestCacheEviction(t *testing.T) {
	c := NewCache(2)

	for i := 0; i < 3; i++ {
		req := Request{
			Model:       "m",
			Messages:    []Message{{Role: "user", Content: string(rune('A' + i))}},
			MaxTokens:   100,
			Temperature: 0.7,
		}
		c.Set(req, &Response{Content: "x", Model: "m"})
	}

	count := 0
	c.mu.RLock()
	count = len(c.entries)
	c.mu.RUnlock()

	if count > 2 {
		t.Errorf("expected max 2 entries after eviction, got %d", count)
	}
}

func TestNativeThinkingModelDetection(t *testing.T) {
	if !isReasoningModel("o1-preview") {
		t.Error("expected o1-preview to be reasoning model")
	}
	if !isReasoningModel("o3-mini") {
		t.Error("expected o3-mini to be reasoning model")
	}
	if !isReasoningModel("o1") {
		t.Error("expected o1 to be reasoning model")
	}
	if isReasoningModel("gpt-4") {
		t.Error("expected gpt-4 to NOT be reasoning model")
	}
	if isReasoningModel("gpt-4o-mini") {
		t.Error("expected gpt-4o-mini to NOT be reasoning model")
	}
}

func TestProviderMapping(t *testing.T) {
	ep := Endpoint{Type: "openai", BaseURL: "https://api.openai.com", Model: "gpt-4", APIKey: "key"}
	p, err := newProvider(ep)
	if err != nil {
		t.Fatalf("newProvider: %v", err)
	}
	if p.Name() != "openai/gpt-4" {
		t.Errorf("expected openai/gpt-4, got %s", p.Name())
	}
}

func TestClientWithEndpoints(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"choices":[{"message":{"content":"test"},"finish_reason":"stop"}],"usage":{"total_tokens":5}}`))
	}))
	defer server.Close()

	endpoints := []Endpoint{
		{Type: "openai", BaseURL: server.URL, Model: "gpt-4o-mini", APIKey: "test"},
	}

	client, err := NewClient(endpoints)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resp, err := client.Complete(context.Background(), Request{
		Messages:  []Message{{Role: "user", Content: "hello"}},
		MaxTokens: 10,
	})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if resp.Content != "test" {
		t.Errorf("expected 'test', got '%s'", resp.Content)
	}

	if client.Router() == nil {
		t.Error("expected router to be initialized")
	}

	if client.Cache() == nil {
		t.Error("expected cache to be initialized")
	}
}
