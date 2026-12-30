package lsm

import "math/rand/v2"

// A skip list is a sorted linked list with express lanes. Every node is on lane
// 0; with probability 1/4 it is also on lane 1, with 1/16 on lane 2, and so on.
// A search runs along the highest lane until it would overshoot, then drops a
// lane: O(log n) with no tree rebalancing. It is the in-memory "memtable".

const maxLevel = 16

type skipNode struct {
	key  string
	val  []byte // nil marks a deletion (tombstone)
	next []*skipNode
}

type skipList struct {
	head  skipNode
	level int
	size  int
}

func newSkipList() *skipList {
	return &skipList{head: skipNode{next: make([]*skipNode, maxLevel)}, level: 1}
}

// findBefore returns, for every lane, the last node with key < target.
func (s *skipList) findBefore(target string) (before [maxLevel]*skipNode) {
	n := &s.head
	for l := s.level - 1; l >= 0; l-- {
		for n.next[l] != nil && n.next[l].key < target {
			n = n.next[l]
		}
		before[l] = n
	}
	return before
}

func (s *skipList) put(key string, val []byte) {
	before := s.findBefore(key)
	if n := before[0].next[0]; n != nil && n.key == key {
		n.val = val
		return
	}
	h := 1
	for h < maxLevel && rand.N(4) == 0 {
		h++
	}
	for ; s.level < h; s.level++ {
		before[s.level] = &s.head
	}
	n := &skipNode{key: key, val: val, next: make([]*skipNode, h)}
	for l := range h {
		n.next[l], before[l].next[l] = before[l].next[l], n
	}
	s.size++
}

// seek returns the first node with key >= target; follow next[0] to iterate.
func (s *skipList) seek(target string) *skipNode {
	return s.findBefore(target)[0].next[0]
}
