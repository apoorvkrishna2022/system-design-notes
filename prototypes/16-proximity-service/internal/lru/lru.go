package lru

import "sync"

// Cache is a least-recently-used cache (stands for Redis with maxmemory-policy
// allkeys-lru). A map gives O(1) lookup; a doubly linked list keeps usage
// order, so the eviction victim is always at the tail.
type Cache[K comparable, V any] struct {
	mu           sync.Mutex
	cap          int
	m            map[K]*entry[K, V]
	head, tail   *entry[K, V]
	Hits, Misses int
}

type entry[K comparable, V any] struct {
	k          K
	v          V
	prev, next *entry[K, V]
}

func New[K comparable, V any](capacity int) *Cache[K, V] {
	return &Cache[K, V]{cap: capacity, m: map[K]*entry[K, V]{}}
}

func (c *Cache[K, V]) unlink(e *entry[K, V]) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		c.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		c.tail = e.prev
	}
}

func (c *Cache[K, V]) pushFront(e *entry[K, V]) {
	e.prev, e.next = nil, c.head
	if c.head != nil {
		c.head.prev = e
	}
	c.head = e
	if c.tail == nil {
		c.tail = e
	}
}

func (c *Cache[K, V]) Get(k K) (v V, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[k]
	if !ok {
		c.Misses++
		return v, false
	}
	c.Hits++
	c.unlink(e)
	c.pushFront(e)
	return e.v, true
}

func (c *Cache[K, V]) Put(k K, v V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.m[k]; ok {
		e.v = v
		c.unlink(e)
		c.pushFront(e)
		return
	}
	e := &entry[K, V]{k: k, v: v}
	c.m[k] = e
	c.pushFront(e)
	if len(c.m) > c.cap {
		victim := c.tail
		c.unlink(victim)
		delete(c.m, victim.k)
	}
}

func (c *Cache[K, V]) Delete(k K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.m[k]; ok {
		c.unlink(e)
		delete(c.m, k)
	}
}

func (c *Cache[K, V]) Counters() (hits, misses int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Hits, c.Misses
}
