// Package lru is a hand-written LRU + TTL cache.
package lru

import (
	"sync"
	"time"
)

// Cache is an LRU cache with TTL (stands in for Redis / Memcached).
//
// LRU needs two things in O(1): find an item by key, and know which item was
// used longest ago. A map gives the first; a doubly linked list ordered by
// recency gives the second. Every hit moves the node to the front, eviction
// removes the node at the back.
type Cache[V any] struct {
	mu       sync.Mutex
	capacity int
	ttl      time.Duration
	now      func() time.Time
	items    map[string]*node[V]
	// head is a sentinel: head.next is the most recent, head.prev the oldest.
	// A sentinel removes all the nil checks from link and unlink.
	head  node[V]
	stats Stats

	inflight map[string]*call[V] // used by GetOrLoad to merge concurrent misses
}

type Stats struct{ Hits, Misses, Evictions, Expired int }

type node[V any] struct {
	key        string
	val        V
	expires    time.Time
	prev, next *node[V]
}

type call[V any] struct {
	done  chan struct{}
	val   V
	stale bool // set if the key was deleted while the load was running
}

func New[V any](capacity int, ttl time.Duration) *Cache[V] {
	c := &Cache[V]{capacity: capacity, ttl: ttl, now: time.Now,
		items: map[string]*node[V]{}, inflight: map[string]*call[V]{}}
	c.head.next, c.head.prev = &c.head, &c.head
	return c
}

func unlink[V any](n *node[V]) { n.prev.next, n.next.prev = n.next, n.prev }

func (c *Cache[V]) pushFront(n *node[V]) {
	n.prev, n.next = &c.head, c.head.next
	c.head.next.prev = n
	c.head.next = n
}

func (c *Cache[V]) Get(key string) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getLocked(key)
}

func (c *Cache[V]) getLocked(key string) (V, bool) {
	n, ok := c.items[key]
	if ok && c.now().After(n.expires) { // lazy expiry: checked on read
		unlink(n)
		delete(c.items, key)
		c.stats.Expired++
		ok = false
	}
	if !ok {
		c.stats.Misses++
		var zero V
		return zero, false
	}
	unlink(n)
	c.pushFront(n)
	c.stats.Hits++
	return n.val, true
}

func (c *Cache[V]) Set(key string, val V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.setLocked(key, val)
}

func (c *Cache[V]) setLocked(key string, val V) {
	if n, ok := c.items[key]; ok {
		unlink(n)
		delete(c.items, key)
	}
	n := &node[V]{key: key, val: val, expires: c.now().Add(c.ttl)}
	c.items[key] = n
	c.pushFront(n)
	if len(c.items) > c.capacity {
		oldest := c.head.prev
		unlink(oldest)
		delete(c.items, oldest.key)
		c.stats.Evictions++
	}
}

// Delete invalidates a key after a write. Deleting (not updating) is safer:
// two concurrent writers cannot leave the older value behind.
func (c *Cache[V]) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n, ok := c.items[key]; ok {
		unlink(n)
		delete(c.items, key)
	}
	// A load already in progress may have read the old row. Do not let it
	// put that value back ("stale set"; memcache leases solve the same race).
	if cl, ok := c.inflight[key]; ok {
		cl.stale = true
		delete(c.inflight, key)
	}
}

// GetOrLoad is the cache-aside read path plus request coalescing: when a hot
// key is missing, one caller queries the database and the rest wait for it,
// which prevents a "thundering herd".
func (c *Cache[V]) GetOrLoad(key string, load func() V) V {
	c.mu.Lock()
	if v, ok := c.getLocked(key); ok {
		c.mu.Unlock()
		return v
	}
	if cl, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		<-cl.done
		return cl.val
	}
	cl := &call[V]{done: make(chan struct{})}
	c.inflight[key] = cl
	c.mu.Unlock()

	cl.val = load()

	c.mu.Lock()
	if !cl.stale {
		c.setLocked(key, cl.val)
		delete(c.inflight, key)
	}
	c.mu.Unlock()
	close(cl.done)
	return cl.val
}

func (c *Cache[V]) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stats
}
