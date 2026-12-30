package btree

import (
	"crypto/rand"
	"slices"
	"testing"
)

func TestKeepsAllKeysSorted(t *testing.T) {
	tree := New(5, 4)
	var want []string
	for range 3000 {
		k := make([]byte, 16)
		rand.Read(k)
		want = append(want, string(k))
		tree.Insert(k)
	}
	var got []string
	var walk func(*page)
	walk = func(p *page) {
		if len(p.keys) > tree.order {
			t.Fatal("overfull page")
		}
		if p.children == nil {
			for _, k := range p.keys {
				got = append(got, string(k))
			}
		}
		for _, c := range p.children {
			walk(c)
		}
	}
	walk(tree.root)
	slices.Sort(want)
	if !slices.Equal(want, got) {
		t.Fatal("tree lost or misordered keys")
	}
}
