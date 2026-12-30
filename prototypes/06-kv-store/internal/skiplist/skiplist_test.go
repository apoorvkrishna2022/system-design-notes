package skiplist

import (
	"fmt"
	"testing"
)

func TestSortedAndReplaces(t *testing.T) {
	l := New[int]()
	for i := range 1000 {
		l.Put(fmt.Sprintf("%04d", (i*211)%500), i)
	}
	prev, n := "", 0
	l.From("", func(k string, _ int) bool {
		if k <= prev {
			t.Fatal("unsorted")
		}
		prev = k
		n++
		return true
	})
	if n != 500 || l.Len() != 500 {
		t.Fatal(n, l.Len())
	}
	if v, ok := l.Get("0000"); !ok || v != 500 {
		t.Fatal("latest value expected", v)
	}
	if _, ok := l.Get("nope"); ok {
		t.Fatal("phantom key")
	}
}
