package pqueue

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestPopsInOrder(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	var want []int
	for range 500 {
		v := rand.IntN(50)
		h.Push(v)
		want = append(want, v)
	}
	slices.Sort(want)
	var got []int
	for v, ok := h.Pop(); ok; v, ok = h.Pop() {
		got = append(got, v)
	}
	if !slices.Equal(got, want) {
		t.Fatal("out of order")
	}
}
