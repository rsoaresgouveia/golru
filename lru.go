// Package golru provides a thread-safe, generic LRU cache with optional TTL.
package golru

import (
	"container/list"
	"sync"
	"time"
)

// entry is the payload stored inside each list element.
type entry[K comparable, V any] struct {
	key       K
	value     V
	expiresAt time.Time // zero value means the entry never expires
}

// Cache is a thread-safe, fixed-capacity LRU cache with optional per-entry TTL.
// The zero value is not usable; construct a Cache with New.
type Cache[K comparable, V any] struct {
	mu       sync.Mutex
	capacity int
	ttl      time.Duration
	clock    func() time.Time
	ll       *list.List
	items    map[K]*list.Element
}

// New creates a Cache that holds at most capacity entries.
//
// A capacity <= 0 creates a cache that stores nothing: Put is a no-op and every
// Get misses. This keeps the constructor total — it never panics on bad input.
func New[K comparable, V any](capacity int, opts ...Option) *Cache[K, V] {
	cfg := config{clock: time.Now}
	for _, opt := range opts {
		opt(&cfg)
	}
	return &Cache[K, V]{
		capacity: capacity,
		ttl:      cfg.ttl,
		clock:    cfg.clock,
		ll:       list.New(),
		items:    make(map[K]*list.Element),
	}
}

// Get returns the value stored for key and true, or the zero value and false if
// the key is absent or its entry has expired. A live hit is promoted to
// most-recently-used; an expired entry is dropped lazily.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	en := el.Value.(*entry[K, V])
	if c.expired(en) {
		c.removeElement(el)
		var zero V
		return zero, false
	}
	c.ll.MoveToFront(el)
	return en.value, true
}

// Put inserts or updates the value for key and marks it most-recently-used.
// When a TTL is configured the entry's expiry is (re)set on every Put. Inserting
// a new key past capacity evicts the least-recently-used entry.
func (c *Cache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.capacity <= 0 {
		return
	}
	var expiresAt time.Time
	if c.ttl > 0 {
		expiresAt = c.clock().Add(c.ttl)
	}
	if el, ok := c.items[key]; ok {
		en := el.Value.(*entry[K, V])
		en.value = value
		en.expiresAt = expiresAt
		c.ll.MoveToFront(el)
		return
	}
	el := c.ll.PushFront(&entry[K, V]{key: key, value: value, expiresAt: expiresAt})
	c.items[key] = el
	if c.ll.Len() > c.capacity {
		if oldest := c.ll.Back(); oldest != nil {
			c.removeElement(oldest)
		}
	}
}

// Contains reports whether key is present and live, without changing recency.
func (c *Cache[K, V]) Contains(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		return false
	}
	return !c.expired(el.Value.(*entry[K, V]))
}

// Remove deletes key from the cache, reporting whether it was present.
func (c *Cache[K, V]) Remove(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		return false
	}
	c.removeElement(el)
	return true
}

// Keys returns the cache's keys ordered from most- to least-recently-used.
// Expired entries are skipped but not evicted.
func (c *Cache[K, V]) Keys() []K {
	c.mu.Lock()
	defer c.mu.Unlock()
	keys := make([]K, 0, c.ll.Len())
	for el := c.ll.Front(); el != nil; el = el.Next() {
		en := el.Value.(*entry[K, V])
		if !c.expired(en) {
			keys = append(keys, en.key)
		}
	}
	return keys
}

// Len returns the number of entries currently stored, including any that have
// expired but not yet been evicted.
func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ll.Len()
}

// Purge removes every entry from the cache.
func (c *Cache[K, V]) Purge() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ll.Init()
	c.items = make(map[K]*list.Element)
}

// expired reports whether en has a TTL that has elapsed. Callers must hold c.mu.
func (c *Cache[K, V]) expired(en *entry[K, V]) bool {
	return !en.expiresAt.IsZero() && !c.clock().Before(en.expiresAt)
}

// removeElement detaches el from both the list and the index. Callers must hold c.mu.
func (c *Cache[K, V]) removeElement(el *list.Element) {
	c.ll.Remove(el)
	delete(c.items, el.Value.(*entry[K, V]).key)
}
