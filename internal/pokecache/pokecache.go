package pokecache

import (
	"time"
	"sync"
)

type Cache struct {
	mu		sync.Mutex
	data 	map[string]cacheEntry
}

type cacheEntry struct {
	createdAt 	time.Time
	val			[]byte
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		c.mu.Lock()
		for name, entry := range c.data {
			if time.Since(entry.createdAt) > interval {
				delete(c.data, name)
			}
		}
		c.mu.Unlock()
	}
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		data: make(map[string]cacheEntry),
	}
	go c.reapLoop(interval)
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := cacheEntry {
		createdAt: time.Now(),
		val: val,
	}
	c.data[key] = entry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.data[key]
	if !ok {
		return nil, false
	}
	return entry.val, true
}