package pokecache

import (
	"time"
)

type Cache struct {
	data 	map[string]cacheEntry
}

type cacheEntry struct {
	createdAt 	time.Time
	val			[]byte
}

func NewCache() Cache {
	return Cache{
		data: make(map[string]cacheEntry),
	}
}

func (c Cache) Add(key string, val []byte) {
	
	entry := cacheEntry {
		createdAt: time.Now(),
		val: val,
	}
	c.data[key] = entry
}

func (c Cache) Get(key string) ([]byte, bool) {
	entry, ok := c.data[key]
	if !ok {
		return nil, false
	}
	return entry.val, true
}