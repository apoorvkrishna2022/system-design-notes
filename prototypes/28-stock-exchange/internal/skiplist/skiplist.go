// Package skiplist is a sorted map from int64 to V. It is a linked list with
// express lanes: every node is also on level i+1 with probability 1/4, so a
// search rides the top lane and drops down, visiting O(log n) nodes on average.
// Unlike a balanced tree it needs no rotations, and the smallest key (the best
// price) is always one pointer away.
package skiplist

const maxLevel = 16

type node[V any] struct {
	key  int64
	val  V
	next []*node[V]
}

// List is not safe for concurrent use.
type List[V any] struct {
	head node[V]
	rng  uint64
	n    int
}

// New returns an empty list.
func New[V any]() *List[V] {
	return &List[V]{head: node[V]{next: make([]*node[V], maxLevel)}, rng: 0x9E3779B97F4A7C15}
}

// height flips biased coins using a xorshift generator. The shape of the list
// never affects its contents, so this randomness does not break determinism.
func (l *List[V]) height() int {
	l.rng ^= l.rng << 13
	l.rng ^= l.rng >> 7
	l.rng ^= l.rng << 17
	h := 1
	for r := l.rng; h < maxLevel && r&3 == 0; r >>= 2 {
		h++
	}
	return h
}

// path returns, for every level, the last node whose key is below key.
func (l *List[V]) path(key int64) (prev [maxLevel]*node[V]) {
	x := &l.head
	for i := maxLevel - 1; i >= 0; i-- {
		for x.next[i] != nil && x.next[i].key < key {
			x = x.next[i]
		}
		prev[i] = x
	}
	return
}

// Get returns the value stored under key.
func (l *List[V]) Get(key int64) (v V, ok bool) {
	if x := l.path(key)[0].next[0]; x != nil && x.key == key {
		return x.val, true
	}
	return v, false
}

// Set inserts or replaces.
func (l *List[V]) Set(key int64, val V) {
	prev := l.path(key)
	if x := prev[0].next[0]; x != nil && x.key == key {
		x.val = val
		return
	}
	x := &node[V]{key: key, val: val, next: make([]*node[V], l.height())}
	for i := range x.next {
		x.next[i], prev[i].next[i] = prev[i].next[i], x
	}
	l.n++
}

// Delete removes key if present.
func (l *List[V]) Delete(key int64) {
	prev := l.path(key)
	x := prev[0].next[0]
	if x == nil || x.key != key {
		return
	}
	for i := range x.next {
		prev[i].next[i] = x.next[i]
	}
	l.n--
}

// Len is the number of keys.
func (l *List[V]) Len() int { return l.n }

// Min returns the value with the smallest key.
func (l *List[V]) Min() (v V, ok bool) {
	if x := l.head.next[0]; x != nil {
		return x.val, true
	}
	return v, false
}

// Ascend visits values in key order until fn returns false.
func (l *List[V]) Ascend(fn func(V) bool) {
	for x := l.head.next[0]; x != nil && fn(x.val); x = x.next[0] {
	}
}
