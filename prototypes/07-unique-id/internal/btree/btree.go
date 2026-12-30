// Package btree is a small insert-only B+tree with a buffer pool, used to
// measure what random versus time-ordered keys do to a database index.
package btree

import "bytes"

// Why does the chapter want time-sortable IDs? One big reason is the primary
// key index. This is a small B+tree, the index structure inside most relational
// databases, with a buffer pool that keeps only some leaf pages in memory.
// Inserting random keys touches random pages; inserting increasing keys keeps
// touching the same, rightmost, page.

type page struct {
	id       int
	keys     [][]byte
	children []*page // nil for a leaf
}

// Tree is an insert-only B+tree.
type Tree struct {
	order    int // maximum keys per page
	root     *page
	pages    int
	Splits   int
	pool     bufferPool
	lastLeaf *page // rightmost leaf
}

// New creates a tree with order keys per page and room for poolPages leaf
// pages in memory.
func New(order, poolPages int) *Tree {
	t := &Tree{order: order, pool: bufferPool{capacity: poolPages}}
	t.root = t.newPage()
	t.lastLeaf = t.root
	return t
}

func (t *Tree) newPage() *page {
	t.pages++
	return &page{id: t.pages}
}

// position is a binary search: the index of the first key greater than k.
func position(keys [][]byte, k []byte) int {
	lo, hi := 0, len(keys)
	for lo < hi {
		mid := (lo + hi) / 2
		if bytes.Compare(keys[mid], k) <= 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// Insert adds a key.
func (t *Tree) Insert(k []byte) {
	sep, right := t.insert(t.root, k)
	if right != nil { // the root split: the tree grows one level
		root := t.newPage()
		root.keys = [][]byte{sep}
		root.children = []*page{t.root, right}
		t.root = root
	}
}

// insert returns a separator key and a new right sibling if p had to split.
func (t *Tree) insert(p *page, k []byte) ([]byte, *page) {
	i := position(p.keys, k)
	if p.children == nil {
		t.pool.touch(p.id)
		p.keys = insertAt(p.keys, i, k)
	} else {
		sep, right := t.insert(p.children[i], k)
		if right == nil {
			return nil, nil
		}
		p.keys = insertAt(p.keys, i, sep)
		p.children = insertAt(p.children, i+1, right)
	}
	if len(p.keys) <= t.order {
		return nil, nil
	}
	return t.split(p, i)
}

func (t *Tree) split(p *page, inserted int) ([]byte, *page) {
	t.Splits++
	right := t.newPage()
	mid := len(p.keys) / 2
	// Append optimisation used by real databases: if the new key went to the
	// far end of the rightmost leaf, inserts are probably sequential, so leave
	// the old page full instead of half empty.
	if p == t.lastLeaf && inserted == len(p.keys)-1 {
		mid = len(p.keys) - 1
	}
	if p.children == nil {
		right.keys = append(right.keys, p.keys[mid:]...)
		p.keys = p.keys[:mid]
		if p == t.lastLeaf {
			t.lastLeaf = right
		}
		t.pool.touch(right.id)
		return right.keys[0], right
	}
	mid = len(p.keys) / 2
	sep := p.keys[mid]
	right.keys = append(right.keys, p.keys[mid+1:]...)
	right.children = append(right.children, p.children[mid+1:]...)
	p.keys, p.children = p.keys[:mid], p.children[:mid+1]
	return sep, right
}

func insertAt[T any](s []T, i int, v T) []T {
	var zero T
	s = append(s, zero)
	copy(s[i+1:], s[i:])
	s[i] = v
	return s
}

// IndexStats describes the index after loading.
type IndexStats struct {
	LeafPages, Splits, Misses int
	FillPct                   float64
}

// Stats walks the leaves.
func (t *Tree) Stats() IndexStats {
	s := IndexStats{Splits: t.Splits, Misses: t.pool.misses}
	keys := 0
	var walk func(*page)
	walk = func(p *page) {
		if p.children == nil {
			s.LeafPages++
			keys += len(p.keys)
			return
		}
		for _, c := range p.children {
			walk(c)
		}
	}
	walk(t.root)
	s.FillPct = 100 * float64(keys) / float64(s.LeafPages*t.order)
	return s
}

// bufferPool is an LRU of page IDs: index 0 is the most recently used. A linear
// scan is fine for the few dozen pages used here.
type bufferPool struct {
	capacity int
	ids      []int
	misses   int
}

func (b *bufferPool) touch(id int) {
	at := -1
	for i, v := range b.ids {
		if v == id {
			at = i
			break
		}
	}
	if at < 0 {
		b.misses++ // would be a disk read
		if len(b.ids) < b.capacity {
			b.ids = append(b.ids, 0)
		}
		at = len(b.ids) - 1
	}
	copy(b.ids[1:at+1], b.ids[:at])
	b.ids[0] = id
}
