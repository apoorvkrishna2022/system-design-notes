package queue

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestHeapOrder(t *testing.T) {
	var h minHeap[int]
	for _, s := range []int{5, 2, 9, 1, 7, 3, 8, 4, 6} {
		h.push(&Item[int]{Payload: s, NextAt: time.Unix(int64(s), 0)})
	}
	for want := 1; want <= 9; want++ {
		if got := h.pop().Payload; got != want {
			t.Fatal(got, want)
		}
	}
}

func TestRetryAndDurability(t *testing.T) {
	path := filepath.Join(t.TempDir(), "j")
	p := Policy{Base: time.Millisecond, Max: 4 * time.Millisecond, MaxAttempts: 5}
	q, err := Open[string](path, p)
	if err != nil {
		t.Fatal(err)
	}
	q.Enqueue("a", "x")
	q.Enqueue("b", "y")
	q.Close()
	if q, err = Open[string](path, p); err != nil || q.Depth() != 2 {
		t.Fatal("restart lost items", err)
	}
	done := make(chan int, 2)
	q.Start(2, func(it Item[string]) error {
		if it.Attempts < 3 {
			return errors.New("down")
		}
		done <- it.Attempts
		return nil
	})
	for range 2 {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("not delivered")
		}
	}
	for q.Depth() > 0 {
		time.Sleep(time.Millisecond)
	}
	q.Close()
	if q, err = Open[string](path, p); err != nil || q.Depth() != 0 {
		t.Fatal("completed items came back", err)
	}
	q.Close()
}

func TestDelayDoubles(t *testing.T) {
	p := Policy{Base: 100 * time.Millisecond, Max: 400 * time.Millisecond}
	for attempt, want := range map[int]time.Duration{1: 100, 2: 200, 3: 400, 9: 400} {
		want *= time.Millisecond
		if d := p.Delay(attempt); d < want*8/10 || d > want*12/10+1 {
			t.Fatal(attempt, d)
		}
	}
}
