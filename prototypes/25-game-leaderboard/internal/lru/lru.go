// Package lru is a hand-written least-recently-used cache: a map for O(1)
// lookup plus a doubly linked list ordered by last use.
package lru

import "sync"

type entry[K comparable, V any] struct {
	k          K
	v          V
	prev, next *entry[K, V]
}

// Cache is safe for concurrent use.
type Cache[K comparable, V any] struct {
	mu           sync.Mutex
	cap          int
	m            map[K]*entry[K, V]
	root         entry[K, V] // sentinel: root.next is newest, root.prev oldest
	hits, misses int
}

func New[K comparable, V any](capacity int) *Cache[K, V] {
	c := &Cache[K, V]{cap: capacity, m: map[K]*entry[K, V]{}}
	c.root.prev, c.root.next = &c.root, &c.root
	return c
}

func unlink[K comparable, V any](e *entry[K, V]) { e.prev.next, e.next.prev = e.next, e.prev }

func (c *Cache[K, V]) front(e *entry[K, V]) {
	e.prev, e.next = &c.root, c.root.next
	e.prev.next, e.next.prev = e, e
}

func (c *Cache[K, V]) Get(k K) (v V, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[k]
	if !ok {
		c.misses++
		return v, false
	}
	c.hits++
	unlink(e)
	c.front(e)
	return e.v, true
}

func (c *Cache[K, V]) Put(k K, v V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.m[k]; ok {
		e.v = v
		unlink(e)
		c.front(e)
		return
	}
	e := &entry[K, V]{k: k, v: v}
	c.m[k] = e
	c.front(e)
	if len(c.m) > c.cap {
		old := c.root.prev
		unlink(old)
		delete(c.m, old.k)
	}
}

// Stats returns hit and miss counts.
func (c *Cache[K, V]) Stats() (hits, misses int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses
}
