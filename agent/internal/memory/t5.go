package memory

import (
	"container/list"
	"sync"
)

type ProcedureEntry struct {
	Key      string
	Template string
}

type ProcedureCache struct {
	mu       sync.RWMutex
	entries  map[string]*list.Element
	order    *list.List
	capacity int
}

type cacheItem struct {
	key string
	val ProcedureEntry
}

func NewProcedureCache(capacity int) *ProcedureCache {
	if capacity <= 0 {
		capacity = 100
	}
	return &ProcedureCache{
		entries:  make(map[string]*list.Element),
		order:    list.New(),
		capacity: capacity,
	}
}

func (c *ProcedureCache) Add(entry ProcedureEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.entries[entry.Key]; ok {
		c.order.MoveToFront(elem)
		elem.Value.(*cacheItem).val = entry
		return
	}

	if c.order.Len() >= c.capacity {
		back := c.order.Back()
		if back != nil {
			item := back.Value.(*cacheItem)
			delete(c.entries, item.key)
			c.order.Remove(back)
		}
	}

	elem := c.order.PushFront(&cacheItem{key: entry.Key, val: entry})
	c.entries[entry.Key] = elem
}

func (c *ProcedureCache) Get(key string) (ProcedureEntry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	elem, ok := c.entries[key]
	if !ok {
		return ProcedureEntry{}, false
	}

	return elem.Value.(*cacheItem).val, true
}

func (c *ProcedureCache) Remove(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.entries[key]
	if !ok {
		return
	}

	delete(c.entries, key)
	c.order.Remove(elem)
}

func (c *ProcedureCache) List() []ProcedureEntry {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entries := make([]ProcedureEntry, 0, len(c.entries))
	for _, elem := range c.entries {
		entries = append(entries, elem.Value.(*cacheItem).val)
	}
	return entries
}

func (c *ProcedureCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.order.Len()
}
