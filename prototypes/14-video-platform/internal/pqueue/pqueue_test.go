package pqueue

import "testing"

func TestPopsInPriorityOrder(t *testing.T) {
	q := New(func(a, b int) bool { return a < b })
	for _, n := range []int{5, 1, 9, 3, 7, 2, 8, 1} {
		q.Push(n)
	}
	last := 0
	for q.Len() > 0 {
		n, _ := q.Pop()
		if n < last {
			t.Fatal("out of order")
		}
		last = n
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("pop from empty")
	}
}
