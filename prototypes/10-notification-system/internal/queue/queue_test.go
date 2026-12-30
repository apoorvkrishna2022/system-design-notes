package queue

import (
	"context"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"prototypes/10-notification-system/internal/domain"
)

func TestHeapReturnsItemsInOrder(t *testing.T) {
	h := NewMinHeap(func(a, b int) bool { return a < b })
	var want []int
	for range 500 {
		v := rand.IntN(100)
		h.Push(v)
		want = append(want, v)
	}
	slices.Sort(want)
	var got []int
	for h.Len() > 0 {
		v, _ := h.Pop()
		got = append(got, v)
	}
	if !slices.Equal(got, want) {
		t.Fatal("heap order wrong")
	}
}

func TestDelayedMessagesWaitAndKeepOrder(t *testing.T) {
	q := NewQueue()
	start := time.Now()
	q.PublishAfter(domain.Delivery{ID: "late"}, 30*time.Millisecond)
	q.PublishAfter(domain.Delivery{ID: "soon"}, 10*time.Millisecond)
	a, _ := q.Consume(context.Background())
	b, _ := q.Consume(context.Background())
	if a.ID != "soon" || b.ID != "late" || time.Since(start) < 30*time.Millisecond {
		t.Fatal(a.ID, b.ID, time.Since(start))
	}
}
