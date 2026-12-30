// Package skiplist is a sorted map with O(log n) insert and search and none of
// the rebalancing of a tree: a linked list with random "express lanes" above it.
// Storage engines use it as the memtable, because writing it out in key order
// is trivial.
package skiplist

import "math/rand/v2"

const maxLevel = 16

type node[V any] struct {
	key  string
	val  V
	next []*node[V] // next[i] is the following node in lane i
}

// List is a sorted map from string to V. It is not goroutine safe.
type List[V any] struct {
	head  *node[V]
	level int
	count int
}

// New creates an empty list.
func New[V any]() *List[V] {
	return &List[V]{head: &node[V]{next: make([]*node[V], maxLevel)}, level: 1}
}

// findPrev returns, for every lane, the last node whose key is before key.
// Start in the highest lane, run right while you can, then drop down.
func (l *List[V]) findPrev(key string) (prev [maxLevel]*node[V]) {
	x := l.head
	for i := l.level - 1; i >= 0; i-- {
		for x.next[i] != nil && x.next[i].key < key {
			x = x.next[i]
		}
		prev[i] = x
	}
	return prev
}

// Put inserts or replaces, returning the previous value.
func (l *List[V]) Put(key string, val V) (old V, replaced bool) {
	prev := l.findPrev(key)
	if n := prev[0].next[0]; n != nil && n.key == key {
		old, n.val = n.val, val
		return old, true
	}
	// Each node reaches one lane higher with probability 1/4.
	h := 1
	for h < maxLevel && rand.IntN(4) == 0 {
		h++
	}
	for ; l.level < h; l.level++ {
		prev[l.level] = l.head
	}
	n := &node[V]{key: key, val: val, next: make([]*node[V], h)}
	for i := range h {
		n.next[i] = prev[i].next[i]
		prev[i].next[i] = n
	}
	l.count++
	return old, false
}

// Get looks a key up.
func (l *List[V]) Get(key string) (val V, ok bool) {
	if n := l.findPrev(key)[0].next[0]; n != nil && n.key == key {
		return n.val, true
	}
	return val, false
}

// From calls fn for every entry with key >= start, in order, until fn returns
// false.
func (l *List[V]) From(start string, fn func(key string, val V) bool) {
	for n := l.findPrev(start)[0].next[0]; n != nil; n = n.next[0] {
		if !fn(n.key, n.val) {
			return
		}
	}
}

// Len is the number of entries.
func (l *List[V]) Len() int { return l.count }
