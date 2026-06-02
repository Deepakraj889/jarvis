package llm

import (
	"crypto/sha256"
	"fmt"
	"sync"
	"time"
)

type CacheEntry struct {
	RequestHash string
	Response    *Response
	CreatedAt   time.Time
	TTL         time.Duration
}

type Cache struct {
	mu      sync.RWMutex
	entries map[string]*CacheEntry
	maxSize int
}

func NewCache(maxSize int) *Cache {
	if maxSize <= 0 {
		maxSize = 100
	}
	return &Cache{
		entries: make(map[string]*CacheEntry),
		maxSize: maxSize,
	}
}

func (c *Cache) Get(req Request) (*Response, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	hash := hashRequest(req)
	entry, ok := c.entries[hash]
	if !ok {
		return nil, false
	}

	if time.Since(entry.CreatedAt) > entry.TTL {
		return nil, false
	}

	return entry.Response, true
}

func (c *Cache) Set(req Request, resp *Response) {
	c.mu.Lock()
	defer c.mu.Unlock()

	hash := hashRequest(req)

	if len(c.entries) >= c.maxSize {
		for k := range c.entries {
			delete(c.entries, k)
			break
		}
	}

	ttl := 5 * time.Minute
	if resp.Usage.TotalTokens > 0 {
		ttl = time.Duration(resp.Usage.TotalTokens) * time.Millisecond
		if ttl > 30*time.Minute {
			ttl = 30 * time.Minute
		}
		if ttl < 30*time.Second {
			ttl = 30 * time.Second
		}
	}

	c.entries[hash] = &CacheEntry{
		RequestHash: hash,
		Response:    resp,
		CreatedAt:   time.Now(),
		TTL:         ttl,
	}
}

func (c *Cache) Invalidate(model string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for hash, entry := range c.entries {
		if entry.Response.Model == model {
			delete(c.entries, hash)
		}
	}
}

func hashRequest(req Request) string {
	h := sha256.New()
	h.Write([]byte(req.Model))
	for _, m := range req.Messages {
		h.Write([]byte(m.Role))
		h.Write([]byte(m.Content))
	}
	h.Write([]byte(fmt.Sprintf("%d", req.MaxTokens)))
	h.Write([]byte(fmt.Sprintf("%f", req.Temperature)))
	return fmt.Sprintf("%x", h.Sum(nil))
}
