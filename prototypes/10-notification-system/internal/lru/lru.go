// Package lru is an LRU cache with expiry (stands for Redis), built from a hash map plus a
// doubly linked list.
//
// The map finds an entry in O(1). The list keeps entries in order of last use:
// touching an entry moves it to the front, so the back is always the least
// recently used one and can be evicted in O(1).
package lru

import (
	"sync"
	"time"
)

type node struct {
	key        string
	value      any
	expires    time.Time
	prev, next *node
}

type LRU struct {
	mu    sync.Mutex
	cap   int
	ttl   time.Duration
	now   func() time.Time
	items map[string]*node
	root  node // sentinel: root.next is newest, root.prev is oldest
}

func NewLRU(capacity int, ttl time.Duration, now func() time.Time) *LRU {
	c := &LRU{cap: capacity, ttl: ttl, now: now, items: map[string]*node{}}
	c.root.next, c.root.prev = &c.root, &c.root
	return c
}

func (c *LRU) unlink(n *node) { n.prev.next, n.next.prev = n.next, n.prev }

func (c *LRU) pushFront(n *node) {
	n.prev, n.next = &c.root, c.root.next
	c.root.next.prev = n
	c.root.next = n
}

func (c *LRU) lookup(key string) (*node, bool) {
	n, ok := c.items[key]
	if ok && c.now().After(n.expires) { // lazy expiry: removed when noticed
		c.unlink(n)
		delete(c.items, key)
		return nil, false
	}
	return n, ok
}

func (c *LRU) insert(key string, v any) {
	if n, ok := c.items[key]; ok {
		c.unlink(n)
	}
	n := &node{key: key, value: v, expires: c.now().Add(c.ttl)}
	c.items[key] = n
	c.pushFront(n)
	if len(c.items) > c.cap {
		oldest := c.root.prev
		c.unlink(oldest)
		delete(c.items, oldest.key)
	}
}

func (c *LRU) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, ok := c.lookup(key)
	if !ok {
		return nil, false
	}
	c.unlink(n)
	c.pushFront(n)
	return n.value, true
}

func (c *LRU) Put(key string, v any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.insert(key, v)
}

// SetIfAbsent checks and writes under ONE lock (Redis: SET key v NX). This
// atomicity is what makes deduplication safe under concurrency.
func (c *LRU) SetIfAbsent(key string, v any) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.lookup(key); ok {
		return false
	}
	c.insert(key, v)
	return true
}

func (c *LRU) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n, ok := c.items[key]; ok {
		c.unlink(n)
		delete(c.items, key)
	}
}
