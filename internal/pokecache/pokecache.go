package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

type Cache struct {
    cache map[string]cacheEntry
    mux   *sync.Mutex
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	value, ok := c.cache[key]
	c.mux.Unlock()
	return value.val, ok
}

func (c *Cache) Add(key string, val []byte) {
	c.mux.Lock()
	c.cache[key] = cacheEntry {
		createdAt: time.Now(),
		val: val,
	}
	c.mux.Unlock()
}

func (c *Cache) reapLoop(interval time.Duration) {
    ticker := time.NewTicker(interval)
    for range ticker.C {
		c.mux.Lock()
		cutoff := time.Now().Add(-interval)
		for key, value := range c.cache {
			if value.createdAt.Before(cutoff) {
    			delete(c.cache, key)
			}
		}
		c.mux.Unlock()
	}
}

func NewCache(interval time.Duration) Cache{
	c := Cache{
		cache: make(map[string]cacheEntry),
		mux: &sync.Mutex{},
	}
	go c.reapLoop(interval)
	return c
}