package queue

import (
	"testing"
	"time"
)

func TestQueueRedeliveryAndDeadLetter(t *testing.T) {
	q := New(time.Millisecond, 2)
	q.Publish("job")
	for i := 0; i < 2; i++ {
		if m, ok := q.Receive(); !ok || m.Attempts != i+1 {
			t.Fatalf("delivery %d: %+v %v", i+1, m, ok)
		}
		time.Sleep(3 * time.Millisecond) // never acked
	}
	if _, ok := q.Receive(); ok {
		t.Fatal("expected no third delivery")
	}
	if p, d := q.Depth(); p != 0 || d != 1 {
		t.Fatalf("pending %d dead %d", p, d)
	}
}
