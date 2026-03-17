package pokecache

import (
	"fmt"
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt	time.Time
	val			[]byte
}

type Cache struct {
	entries		map[string]cacheEntry
	mu			sync.Mutex
}

func NewCache(t time.Duration) *Cache {
	cache := Cache{
		entries: make(map[string]cacheEntry),
	}
	ticker := time.NewTicker(t)
	go func() {
		for {
			<-ticker.C
			cache.reapLoop(t)

		}		
	}()
	return &cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry{
		createdAt: time.Now(),
		val: val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool){
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	
	return e.val, true
}

func (c *Cache) reapLoop(t time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.entries {
		elapsed := time.Since(v.createdAt)
		if elapsed > t {
			delete(c.entries, k)
		}
	}

}


func (c *Cache) PrintCache() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.entries {
		fmt.Printf("[%v] createdAt: %v \n",k , v.createdAt)
	}
}