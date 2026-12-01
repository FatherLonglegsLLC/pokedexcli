package pokecache
import (
	"time"
	"sync"
)

type Cache struct {
	mu	sync.Mutex
	data map[string]cacheEntry
}

type cacheEntry struct {
	createdAt time.Time 
	val []byte 
}

func NewCache(interval time.Duration) *Cache {
	newb := &Cache{
		data: make(map[string]cacheEntry),
	}
	go newb.reapLoop(interval)
	return newb 
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = cacheEntry{
		val: val,
		createdAt: time.Now(),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	held, ok := c.data[key]
	if !ok {
		return nil, false
	}
	return held.val, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		c.mu.Lock()
		cutoff := time.Now().Add(-interval)
		for key, entry := range c.data {

			if entry.createdAt.Before(cutoff) {
				delete(c.data, key)
			}
		}
		c.mu.Unlock()
		
	}	
}