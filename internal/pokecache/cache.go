package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	maps map[string]cacheEntry
	mu   sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		maps: make(map[string]cacheEntry),
	}

	go cache.reaploop(interval)
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.maps[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	cacheEntry, ok := c.maps[key]
	if !ok {
		return []byte{}, false
	}
	return cacheEntry.val, true
}

func (c *Cache) reaploop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		timeLimit := time.Now().Add(-interval)
		for k, v := range c.maps {
			if v.createdAt.Before(timeLimit) {
				delete(c.maps, k)
			}
		}
		c.mu.Unlock()
	}
}
