package btree

// Package btree: a B+tree is what a relational database uses for an index: keys are sorted,
// all data sits in the leaves, and leaves are chained so a range scan is
// "walk down once, then walk right". It can only order by ONE dimension, which
// is the whole reason geohashes exist.
const fanout = 32 // max keys per node

type key struct {
	K  string // indexed column value (order preserving encoding)
	ID int    // row id: makes duplicate column values unique
}

func (a key) less(b key) bool { return a.K < b.K || (a.K == b.K && a.ID < b.ID) }

type bnode struct {
	keys []key
	kids []*bnode // nil for leaves
	next *bnode   // leaf chain
}

type Tree struct{ root *bnode }

func New() *Tree { return &Tree{root: &bnode{}} }

// search returns the index of the first key >= k (binary search by hand).
func search(keys []key, k key) int {
	lo, hi := 0, len(keys)
	for lo < hi {
		mid := (lo + hi) / 2
		if keys[mid].less(k) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// childFor picks the subtree for k. Separator keys[i] is the smallest key in
// kids[i+1], so an exact match goes right.
func childFor(n *bnode, k key) int {
	i := search(n.keys, k)
	if i < len(n.keys) && n.keys[i] == k {
		i++
	}
	return i
}

func (t *Tree) Insert(k string, id int) {
	sep, right := insert(t.root, key{k, id})
	if right != nil { // root split: the tree grows upwards, staying balanced
		t.root = &bnode{keys: []key{sep}, kids: []*bnode{t.root, right}}
	}
}

func insert(n *bnode, k key) (key, *bnode) {
	if n.kids == nil {
		i := search(n.keys, k)
		if i < len(n.keys) && n.keys[i] == k {
			return key{}, nil
		}
		n.keys = append(n.keys, key{})
		copy(n.keys[i+1:], n.keys[i:])
		n.keys[i] = k
		if len(n.keys) <= fanout {
			return key{}, nil
		}
		m := len(n.keys) / 2
		r := &bnode{keys: append([]key(nil), n.keys[m:]...), next: n.next}
		n.keys, n.next = n.keys[:m], r
		return r.keys[0], r // leaves copy the separator up
	}
	i := childFor(n, k)
	sep, right := insert(n.kids[i], k)
	if right == nil {
		return key{}, nil
	}
	n.keys = append(n.keys, key{})
	copy(n.keys[i+1:], n.keys[i:])
	n.keys[i] = sep
	n.kids = append(n.kids, nil)
	copy(n.kids[i+2:], n.kids[i+1:])
	n.kids[i+1] = right
	if len(n.keys) <= fanout {
		return key{}, nil
	}
	m := len(n.keys) / 2
	up := n.keys[m] // internal nodes move the separator up
	r := &bnode{keys: append([]key(nil), n.keys[m+1:]...), kids: append([]*bnode(nil), n.kids[m+1:]...)}
	n.keys, n.kids = n.keys[:m], n.kids[:m+1]
	return up, r
}

// Delete removes a key from its leaf. Underfull nodes are not merged: the tree
// stays correct, only less compact (many real databases also delete lazily).
func (t *Tree) Delete(k string, id int) bool {
	target := key{k, id}
	n := t.root
	for n.kids != nil {
		n = n.kids[childFor(n, target)]
	}
	i := search(n.keys, target)
	if i == len(n.keys) || n.keys[i] != target {
		return false
	}
	n.keys = append(n.keys[:i], n.keys[i+1:]...)
	return true
}

// Range calls fn for every row id with lo <= column < hi and returns how many
// index entries it had to touch.
func (t *Tree) Range(lo, hi string, fn func(id int)) (examined int) {
	start := key{lo, -1 << 62}
	n := t.root
	for n.kids != nil {
		n = n.kids[childFor(n, start)]
	}
	for i := search(n.keys, start); n != nil; n, i = n.next, 0 {
		for ; i < len(n.keys); i++ {
			if n.keys[i].K >= hi {
				return examined
			}
			examined++
			fn(n.keys[i].ID)
		}
	}
	return examined
}
