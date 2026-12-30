package repository

import "time"

// LRU is the in-memory cache that runs on each cache node (the role memcached
// or Redis plays). A map gives O(1) lookup; a doubly linked list keeps entries
// in recency order so the least recently used one can be evicted in O(1).
type LRU struct {
	capacity int
	ttl      time.Duration // 0 = never expires
	now      func() time.Time
	items    map[string]*entry
	head     entry // sentinel: head.next is newest, head.prev is oldest
}

type entry struct {
	key, value string
	expires    time.Time
	prev, next *entry
}

// NewLRU creates a cache holding at most capacity entries.
func NewLRU(capacity int, ttl time.Duration, now func() time.Time) *LRU {
	if now == nil {
		now = time.Now
	}
	c := &LRU{capacity: max(capacity, 1), ttl: ttl, now: now, items: map[string]*entry{}}
	c.head.next, c.head.prev = &c.head, &c.head // empty circular list
	return c
}

func (c *LRU) unlink(e *entry) {
	e.prev.next, e.next.prev = e.next, e.prev
}

func (c *LRU) pushFront(e *entry) {
	e.prev, e.next = &c.head, c.head.next
	c.head.next.prev = e
	c.head.next = e
}

// Get returns the value and marks the entry as recently used. Expired entries
// are removed lazily, when somebody asks for them.
func (c *LRU) Get(key string) (string, bool) {
	e, ok := c.items[key]
	if !ok {
		return "", false
	}
	if c.ttl > 0 && !c.now().Before(e.expires) {
		c.unlink(e)
		delete(c.items, key)
		return "", false
	}
	c.unlink(e)
	c.pushFront(e)
	return e.value, true
}

// Put inserts or refreshes an entry, evicting the oldest one if full.
func (c *LRU) Put(key, value string) {
	if e, ok := c.items[key]; ok {
		c.unlink(e)
		delete(c.items, key)
	}
	if len(c.items) >= c.capacity {
		oldest := c.head.prev
		c.unlink(oldest)
		delete(c.items, oldest.key)
	}
	e := &entry{key: key, value: value, expires: c.now().Add(c.ttl)}
	c.items[key] = e
	c.pushFront(e)
}

// Len is the number of entries held.
func (c *LRU) Len() int { return len(c.items) }
