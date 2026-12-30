// Package lru is what a CDN edge does with its limited disk: evict what was
// used least recently. A map finds an entry in O(1); a doubly linked list keeps
// entries in recency order, so "move to front" and "drop last" are O(1) too.
package lru

type entry struct {
	key        int
	prev, next *entry
}

type Cache struct {
	cap   int
	items map[int]*entry
	root  entry // sentinel: root.next is newest, root.prev is oldest
}

func New(capacity int) *Cache {
	c := &Cache{cap: capacity, items: map[int]*entry{}}
	c.root.next, c.root.prev = &c.root, &c.root
	return c
}

func (c *Cache) unlink(e *entry) { e.prev.next, e.next.prev = e.next, e.prev }

func (c *Cache) pushFront(e *entry) {
	e.prev, e.next = &c.root, c.root.next
	e.prev.next, e.next.prev = e, e
}

// Touch looks up key, inserting it if absent. It reports whether it was a hit.
func (c *Cache) Touch(key int) bool {
	if e, ok := c.items[key]; ok {
		c.unlink(e)
		c.pushFront(e)
		return true
	}
	if c.cap <= 0 {
		return false
	}
	if len(c.items) >= c.cap {
		old := c.root.prev
		c.unlink(old)
		delete(c.items, old.key)
	}
	e := &entry{key: key}
	c.items[key] = e
	c.pushFront(e)
	return false
}
