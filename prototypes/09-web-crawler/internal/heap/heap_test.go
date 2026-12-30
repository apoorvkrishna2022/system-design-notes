package heap

import (
	"math/rand/v2"
	"testing"
)

func TestPopsInOrder(t *testing.T) {
	h := New(func(a, b int) bool { return a < b })
	for _, v := range rand.Perm(500) {
		h.Push(v)
	}
	for i := 0; i < 500; i++ {
		if got := h.Pop(); got != i {
			t.Fatal(got, i)
		}
	}
}
