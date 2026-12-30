// Package skiplist is a hand-written sorted multiset of int64, the structure
// behind Redis sorted sets.
package skiplist

import "math/rand/v2"

// List is a linked list with express lanes: each node appears on level 0, and
// with probability 1/4 also one level higher, and so on. A search runs along
// the top lane and drops down when the next node is too big, giving O(log n)
// without any tree rebalancing.
type List struct {
	head   node
	level  int
	length int
	tail   int64
}

const maxLevel = 16

type node struct {
	score int64
	next  []*node
}

func New() *List { return &List{head: node{next: make([]*node, maxLevel)}, level: 1} }

func (s *List) Insert(score int64) {
	var update [maxLevel]*node // last node before the spot, on each level
	n := &s.head
	for l := s.level - 1; l >= 0; l-- {
		for n.next[l] != nil && n.next[l].score <= score {
			n = n.next[l]
		}
		update[l] = n
	}
	h := 1
	for h < maxLevel && rand.IntN(4) == 0 {
		h++
	}
	for ; s.level < h; s.level++ {
		update[s.level] = &s.head
	}
	nw := &node{score: score, next: make([]*node, h)}
	for l := 0; l < h; l++ {
		nw.next[l] = update[l].next[l]
		update[l].next[l] = nw
	}
	if nw.next[0] == nil {
		s.tail = score
	}
	s.length++
}

// RemoveUpTo deletes every score <= limit. They are all at the front.
func (s *List) RemoveUpTo(limit int64) {
	for first := s.head.next[0]; first != nil && first.score <= limit; first = s.head.next[0] {
		for l := range first.next {
			s.head.next[l] = first.next[l]
		}
		s.length--
	}
}

func (s *List) Len() int { return s.length }

func (s *List) Min() (int64, bool) {
	if s.length == 0 {
		return 0, false
	}
	return s.head.next[0].score, true
}

func (s *List) Max() (int64, bool) { return s.tail, s.length > 0 }
