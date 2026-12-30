// Package skiplist is the ordered structure inside a Redis sorted set.
//
// Level 0 is a sorted linked list. Each node is also, with probability 1/4,
// part of level 1, then 1/4 of those part of level 2, and so on. A search
// starts at the top, runs right while the next node is still before the target,
// then drops a level: like express trains, about O(log n) hops.
//
// Every forward pointer also stores its SPAN, the number of level-0 steps it
// skips. Adding up spans while searching gives the node's position, which is
// how "what is my rank?" costs O(log n) instead of counting everyone above.
package skiplist

import "math/rand/v2"

const (
	maxLevel = 32
	branch   = 4 // 1 node in 4 is promoted a level (the value Redis uses)
)

// Key orders a leaderboard: higher score first, then earlier, then by id.
type Key struct {
	Score int64
	Seq   int64
	User  string
}

// Before reports whether a ranks ahead of b.
func (a Key) Before(b Key) bool {
	if a.Score != b.Score {
		return a.Score > b.Score
	}
	if a.Seq != b.Seq {
		return a.Seq < b.Seq
	}
	return a.User < b.User
}

type link struct {
	next *node
	span int
}

type node struct {
	key   Key
	links []link
}

// List is not safe for concurrent use; the repository locks around it.
type List struct {
	head   *node
	level  int
	length int
	rng    *rand.Rand
}

func New() *List {
	return &List{head: &node{links: make([]link, maxLevel)}, level: 1, rng: rand.New(rand.NewPCG(1, 2))}
}

func (l *List) Len() int { return l.length }

func (l *List) randomLevel() int {
	lvl := 1
	for lvl < maxLevel && l.rng.IntN(branch) == 0 {
		lvl++
	}
	return lvl
}

// path finds, on every level, the last node before k and its position.
func (l *List) path(k Key) (prev [maxLevel]*node, pos [maxLevel]int) {
	x := l.head
	for i := l.level - 1; i >= 0; i-- {
		if i < l.level-1 {
			pos[i] = pos[i+1]
		}
		for x.links[i].next != nil && x.links[i].next.key.Before(k) {
			pos[i] += x.links[i].span
			x = x.links[i].next
		}
		prev[i] = x
	}
	return prev, pos
}

// Insert adds a key that is not already present.
func (l *List) Insert(k Key) {
	prev, pos := l.path(k)
	lvl := l.randomLevel()
	for i := l.level; i < lvl; i++ { // new express lanes start at the head
		prev[i], pos[i] = l.head, 0
		l.head.links[i].span = l.length
	}
	l.level = max(l.level, lvl)
	n := &node{key: k, links: make([]link, lvl)}
	for i := 0; i < lvl; i++ {
		before := pos[0] - pos[i] // nodes between prev[i] and the new node
		n.links[i] = link{prev[i].links[i].next, prev[i].links[i].span - before}
		prev[i].links[i] = link{n, before + 1}
	}
	for i := lvl; i < l.level; i++ {
		prev[i].links[i].span++ // higher lanes now jump over one more node
	}
	l.length++
}

// Delete removes k and reports whether it was there.
func (l *List) Delete(k Key) bool {
	prev, _ := l.path(k)
	n := prev[0].links[0].next
	if n == nil || n.key != k {
		return false
	}
	for i := 0; i < l.level; i++ {
		if prev[i].links[i].next == n {
			prev[i].links[i] = link{n.links[i].next, prev[i].links[i].span + n.links[i].span - 1}
		} else {
			prev[i].links[i].span--
		}
	}
	for l.level > 1 && l.head.links[l.level-1].next == nil {
		l.level--
	}
	l.length--
	return true
}

// CountBefore returns how many keys rank strictly ahead of k (k need not be
// present), and how many nodes the walk touched.
func (l *List) CountBefore(k Key) (count, hops int) {
	x := l.head
	for i := l.level - 1; i >= 0; i-- {
		for x.links[i].next != nil && x.links[i].next.key.Before(k) {
			count += x.links[i].span
			x = x.links[i].next
			hops++
		}
	}
	return count, hops
}

// Range returns up to n keys starting at 1-based position from: O(log N) to
// find the start using spans, then O(n) along level 0.
func (l *List) Range(from, n int) []Key {
	if from < 1 {
		from = 1
	}
	x, at := l.head, 0
	for i := l.level - 1; i >= 0; i-- {
		for x.links[i].next != nil && at+x.links[i].span < from {
			at += x.links[i].span
			x = x.links[i].next
		}
	}
	var out []Key
	for x = x.links[0].next; x != nil && len(out) < n; x = x.links[0].next {
		out = append(out, x.key)
	}
	return out
}
