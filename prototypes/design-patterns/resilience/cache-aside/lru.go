package main

import (
	"sync"
	"time"
)

// node is one entry of a doubly linked list ordered by recency of use.
type node struct {
	key, val   string
	expires    time.Time
	prev, next *node
}

// Cache is a hand-written LRU with TTL; it stands in for Redis or Memcached.
// The map finds a node in O(1); the list moves and evicts it in O(1).
type Cache struct {
	mu    sync.Mutex
	cap   int
	ttl   time.Duration
	items map[string]*node
	root  node // sentinel: root.next is newest, root.prev is oldest
}

func NewCache(capacity int, ttl time.Duration) *Cache {
	c := &Cache{cap: capacity, ttl: ttl, items: map[string]*node{}}
	c.root.prev, c.root.next = &c.root, &c.root
	return c
}

func (c *Cache) unlink(n *node) { n.prev.next, n.next.prev = n.next, n.prev }

func (c *Cache) pushFront(n *node) {
	n.prev, n.next = &c.root, c.root.next
	n.prev.next, n.next.prev = n, n
}

func (c *Cache) Get(k string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.items[k]
	if n == nil {
		return "", false
	}
	c.unlink(n)
	if time.Now().After(n.expires) {
		delete(c.items, k)
		return "", false
	}
	c.pushFront(n)
	return n.val, true
}

func (c *Cache) Set(k, v string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n := c.items[k]; n != nil {
		c.unlink(n)
		delete(c.items, k)
	}
	n := &node{key: k, val: v, expires: time.Now().Add(c.ttl)}
	c.items[k] = n
	c.pushFront(n)
	if len(c.items) > c.cap {
		old := c.root.prev
		c.unlink(old)
		delete(c.items, old.key)
	}
}

func (c *Cache) Delete(k string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n := c.items[k]; n != nil {
		c.unlink(n)
		delete(c.items, k)
	}
}
