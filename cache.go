package cache

import (
	"sync"
	"time"
)

// Cache is a concurrent safe cache with optional TTL support.
type Cache[K comparable, V any] struct {
	mux       sync.RWMutex
	ttl       *time.Duration
	data      map[K]V
	evictions map[K]*time.Timer
}

// NewCache creates a cache without TTL.
func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{
		data:      make(map[K]V),
		evictions: make(map[K]*time.Timer),
	}
}

// NewCacheWithTTL creates a cache with a default TTL applied to every item inserted using
// the standard AddIfNotPresent and CreateIfNotPresent methods.
func NewCacheWithTTL[K comparable, V any](ttl time.Duration) *Cache[K, V] {
	return &Cache[K, V]{
		ttl:       &ttl,
		data:      make(map[K]V),
		evictions: make(map[K]*time.Timer),
	}
}

// GetCachedValue returns the cached value for the provided key, if any.
func (c *Cache[K, V]) GetCachedValue(key K) (V, bool) {
	c.mux.RLock()
	defer c.mux.RUnlock()
	value, ok := c.data[key]
	return value, ok
}

// CreateIfNotPresent adds a new entry to the cache if the key is not already present.
// If a default TTL is configured on the cache it will be applied to the inserted value.
func (c *Cache[K, V]) CreateIfNotPresent(key K, f func() V) V {
	c.mux.Lock()
	defer c.mux.Unlock()
	ret, ok := c.data[key]
	if ok {
		return ret
	}
	ret = f()
	c.data[key] = ret
	c.scheduleEviction(key, c.ttl)
	return ret
}

// CreateIfNotPresentWithTTL adds a new entry to the cache if the key is not already
// present, applying the provided TTL to the inserted value.
func (c *Cache[K, V]) CreateIfNotPresentWithTTL(key K, ttl time.Duration, f func() V) V {
	return c.createIfNotPresentWithTTL(key, &ttl, f)
}

// AddIfNotPresent inserts the provided value if the key is not already present.
// If a default TTL is configured on the cache it will be applied to the inserted value.
func (c *Cache[K, V]) AddIfNotPresent(key K, value V) V {
	c.mux.Lock()
	defer c.mux.Unlock()
	existing, ok := c.data[key]
	if ok {
		return existing
	}
	c.data[key] = value
	c.scheduleEviction(key, c.ttl)
	return value
}

// AddIfNotPresentWithTTL inserts the provided value if the key is not already present,
// applying the provided TTL to the inserted value.
func (c *Cache[K, V]) AddIfNotPresentWithTTL(key K, value V, ttl time.Duration) V {
	c.mux.Lock()
	defer c.mux.Unlock()
	existing, ok := c.data[key]
	if ok {
		return existing
	}
	c.data[key] = value
	c.scheduleEviction(key, &ttl)
	return value
}

// Close stops all eviction timers.
func (c *Cache[K, V]) Close() error {
	c.mux.Lock()
	defer c.mux.Unlock()
	for k, t := range c.evictions {
		t.Stop()
		delete(c.evictions, k)
	}
	return nil
}

// Set inserts or replaces the value for the given key. If a default TTL is
// configured on the cache it will be applied (resetting the eviction timer
// for an existing key).
func (c *Cache[K, V]) Set(key K, value V) {
	c.mux.Lock()
	defer c.mux.Unlock()
	c.data[key] = value
	c.scheduleEviction(key, c.ttl)
}

func (c *Cache[K, V]) createIfNotPresentWithTTL(key K, ttl *time.Duration, f func() V) V {
	c.mux.Lock()
	defer c.mux.Unlock()
	ret, ok := c.data[key]
	if ok {
		return ret
	}
	ret = f()
	c.data[key] = ret
	c.scheduleEviction(key, ttl)
	return ret
}

func (c *Cache[K, V]) scheduleEviction(key K, ttl *time.Duration) {
	if ttl == nil {
		return
	}
	if existingTimer, ok := c.evictions[key]; ok {
		existingTimer.Stop()
	}
	c.evictions[key] = time.AfterFunc(*ttl, func() {
		c.mux.Lock()
		defer c.mux.Unlock()
		delete(c.data, key)
		delete(c.evictions, key)
	})
}
