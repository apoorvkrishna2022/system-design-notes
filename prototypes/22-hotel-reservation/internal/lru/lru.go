// Package lru is a hand-written LRU cache with TTL.
package lru

import (
	"sync"
	"time"
)

// LRU cache with TTL, standing in for Redis.
//
// A map gives O(1) lookup; a doubly linked list keeps entries in order of last
// use. Every hit moves its node to the front, so when the cache is full the node
// at the back is the least recently used and is evicted in O(1). The TTL bounds
// how long a wrong value can live even if an update is lost.

type node struct {
	key        string
	val        int
	expires    time.Time
	prev, next *node
}

type Cache struct {
	mu           sync.Mutex
	cap          int
	ttl          time.Duration
	now          func() time.Time // injectable for tests
	items        map[string]*node
	head         node // sentinel: head.next is newest, head.prev is oldest
	Hits, Misses int
}

func New(capacity int, ttl time.Duration) *Cache {
	c := &Cache{cap: capacity, ttl: ttl, now: time.Now, items: map[string]*node{}}
	c.head.next, c.head.prev = &c.head, &c.head
	return c
}

func (c *Cache) unlink(n *node) { n.prev.next, n.next.prev = n.next, n.prev }

func (c *Cache) pushFront(n *node) {
	n.prev, n.next = &c.head, c.head.next
	c.head.next.prev = n
	c.head.next = n
}

func (c *Cache) Get(key string) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.items[key]
	if n == nil || c.now().After(n.expires) {
		if n != nil {
			c.unlink(n)
			delete(c.items, key)
		}
		c.Misses++
		return 0, false
	}
	c.unlink(n)
	c.pushFront(n)
	c.Hits++
	return n.val, true
}

func (c *Cache) Put(key string, val int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n := c.items[key]; n != nil {
		c.unlink(n)
		delete(c.items, key)
	}
	n := &node{key: key, val: val, expires: c.now().Add(c.ttl)}
	c.items[key] = n
	c.pushFront(n)
	if len(c.items) > c.cap {
		oldest := c.head.prev
		c.unlink(oldest)
		delete(c.items, oldest.key)
	}
}

func (c *Cache) Stats() (hits, misses int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Hits, c.Misses
}
