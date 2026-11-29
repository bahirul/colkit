package colkit

import (
	"container/list"
	"sync"
)

type lruEntry[K comparable, V any] struct {
	key   K
	value V
}

// LRUCache is a fixed-capacity least-recently-used cache safe for concurrent use
// An LRUCache must not be copied after first use
type LRUCache[K comparable, V any] struct {
	// mu protects capacity, entries, and recency
	mu       sync.Mutex
	capacity int
	entries  map[K]*list.Element
	recency  list.List
}

// NewLRUCache returns an empty cache with the given capacity
func NewLRUCache[K comparable, V any](capacity int) *LRUCache[K, V] {
	if capacity < 0 {
		panic("colkit: negative LRU cache capacity")
	}

	cache := &LRUCache[K, V]{capacity: capacity}
	if capacity > 0 {
		cache.entries = make(map[K]*list.Element, capacity)
	}

	return cache
}

// Get returns the value for key and marks a found entry as most recently used
func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	element, found := c.entries[key]
	if !found {
		var zero V

		return zero, false
	}

	c.recency.MoveToFront(element)
	return element.Value.(*lruEntry[K, V]).value, true
}

// Put inserts or updates a value and marks it as most recently used
func (c *LRUCache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.capacity == 0 {
		return
	}

	if element, found := c.entries[key]; found {
		element.Value.(*lruEntry[K, V]).value = value
		c.recency.MoveToFront(element)

		return
	}

	// keys unequal to themselves cannot be retrieved or deleted from the map
	if key != key {
		return
	}

	if len(c.entries) == c.capacity {
		oldest := c.recency.Back()
		delete(c.entries, oldest.Value.(*lruEntry[K, V]).key)
		c.recency.Remove(oldest)
	}

	entry := &lruEntry[K, V]{key: key, value: value}
	c.entries[key] = c.recency.PushFront(entry)
}

// Len returns the number of retained entries without changing recency
func (c *LRUCache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.entries)
}
