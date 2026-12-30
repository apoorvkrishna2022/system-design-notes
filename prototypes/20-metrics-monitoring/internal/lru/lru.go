// Package lru is a least-recently-used cache with a TTL. LRU eviction bounds
// memory; the TTL bounds staleness. It needs two structures: a map to find an
// entry in O(1), and a doubly linked list ordered by last use to know what to
// evict, also in O(1).
package lru

import "sync"

type node[V any] struct {
	key        string
	val        V
	expires    int64
	prev, next *node[V]
}

type Cache[V any] struct {
	mu           sync.Mutex
	cap          int
	ttl          int64
	items        map[string]*node[V]
	root         node[V] // sentinel: root.next is newest, root.prev oldest
	hits, misses int
}

func New[V any](capacity int, ttl int64) *Cache[V] {
	c := &Cache[V]{cap: capacity, ttl: ttl, items: map[string]*node[V]{}}
	c.root.next, c.root.prev = &c.root, &c.root
	return c
}

func (c *Cache[V]) unlink(n *node[V]) { n.prev.next, n.next.prev = n.next, n.prev }

func (c *Cache[V]) pushFront(n *node[V]) {
	n.prev, n.next = &c.root, c.root.next
	n.prev.next, n.next.prev = n, n
}

func (c *Cache[V]) Get(key string, now int64) (v V, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.items[key]
	if n == nil || now >= n.expires {
		c.misses++
		return v, false
	}
	c.unlink(n)
	c.pushFront(n)
	c.hits++
	return n.val, true
}

func (c *Cache[V]) Put(key string, v V, now int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n := c.items[key]; n != nil {
		c.unlink(n)
	}
	n := &node[V]{key: key, val: v, expires: now + c.ttl}
	c.items[key] = n
	c.pushFront(n)
	if len(c.items) > c.cap {
		old := c.root.prev
		c.unlink(old)
		delete(c.items, old.key)
	}
}

// Counts returns cache hits and misses.
func (c *Cache[V]) Counts() (hits, misses int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses
}
