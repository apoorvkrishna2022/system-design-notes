package queue

import (
	"fmt"
	"testing"
)

func TestDropsOldest(t *testing.T) {
	q := New[int](3)
	for i := range 5 {
		q.Push(i)
	}
	q.Close()
	var got []int
	for v, ok := q.Pop(); ok; v, ok = q.Pop() {
		got = append(got, v)
	}
	if fmt.Sprint(got) != "[2 3 4]" || q.DroppedCount() != 2 {
		t.Fatal(got)
	}
}
