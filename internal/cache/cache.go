package cache

import (
	"sync"
	"time"
)

// entry holds a cached value with expiration
type entry struct {
	value     any
	expiresAt time.Time
}

// Cache is a simple thread-safe cache with TTL support
type Cache struct {
	data   sync.Map
	ttl    time.Duration
	stopCh chan struct{}
}

// New creates a new cache with the given TTL.
func New(ttl time.Duration) *Cache {
	c := &Cache{
		ttl:    ttl,
		stopCh: make(chan struct{}),
	}
	go c.cleanup()
	return c
}

// Close stops the cleanup goroutine and releases resources
func (c *Cache) Close() {
	close(c.stopCh)
}

// Get retrieves a value from the cache
func (c *Cache) Get(key string) (any, bool) {
	v, ok := c.data.Load(key)
	if !ok {
		return nil, false
	}

	e, ok := v.(entry)
	if !ok {
		// cache is corrupted
		c.data.Delete(key)
		return nil, false
	}
	if time.Now().After(e.expiresAt) {
		c.data.Delete(key)
		return nil, false
	}

	return e.value, true
}

// Set stores a value in the cache
func (c *Cache) Set(key string, value any) {
	c.data.Store(key, entry{
		value:     value,
		expiresAt: time.Now().Add(c.ttl),
	})
}

// GetOrSet returns the cached value or cals fn to compute and cache it
func (c *Cache) GetOrSet(key string, fn func() (any, error)) (any, error) {
	if v, ok := c.Get(key); ok {
		return v, nil
	}

	v, err := fn()
	if err != nil {
		return nil, err
	}

	c.Set(key, v)
	return v, nil
}

// cleanup periodically removes expired entries
func (c *Cache) cleanup() {
	ticker := time.NewTicker(c.ttl)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			now := time.Now()
			c.data.Range(func(key, value any) bool {
				if e := value.(entry); now.After(e.expiresAt) {
					c.data.Delete(key)
				}
				return true
			})
		}
	}
}
