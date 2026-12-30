package lru

// Package lru is an LRU cache with TTL (stands for Redis/Memcached).
//
// The map finds an entry in O(1); the doubly linked list keeps entries in
// recency order so the eviction victim is also found in O(1). Each entry is a
// node in both structures.

import (
	"sync"
	"time"
)

type entry struct {
	key, val   string
	expires    time.Time
	prev, next *entry
}

type Cache struct {
	mu       sync.Mutex
	capacity int
	items    map[string]*entry
	// head is a sentinel closing the list into a ring: head.next is the most
	// recently used entry, head.prev the least. No nil checks needed.
	head         entry
	now          func() time.Time
	hits, misses int
}

func New(capacity int, now func() time.Time) *Cache {
	c := &Cache{capacity: capacity, items: map[string]*entry{}, now: now}
	c.head.next, c.head.prev = &c.head, &c.head
	return c
}

func (c *Cache) unlink(e *entry) { e.prev.next, e.next.prev = e.next, e.prev }

func (c *Cache) pushFront(e *entry) {
	e.prev, e.next = &c.head, c.head.next
	e.prev.next, e.next.prev = e, e
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if ok && c.now().After(e.expires) { // expired entries are removed lazily
		c.unlink(e)
		delete(c.items, key)
		ok = false
	}
	if !ok {
		c.misses++
		return "", false
	}
	c.hits++
	c.unlink(e)
	c.pushFront(e)
	return e.val, true
}

func (c *Cache) Put(key, val string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.items[key]; ok {
		c.unlink(e)
		delete(c.items, key)
	}
	e := &entry{key: key, val: val, expires: c.now().Add(ttl)}
	c.items[key] = e
	c.pushFront(e)
	if len(c.items) > c.capacity {
		victim := c.head.prev
		c.unlink(victim)
		delete(c.items, victim.key)
	}
}

func (c *Cache) Stats() (hits, misses int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses
}
