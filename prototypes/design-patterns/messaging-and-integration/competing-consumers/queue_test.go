package main

import (
	"sync"
	"testing"
	"time"
)

func TestEachJobGoesToOneConsumer(t *testing.T) {
	q := NewQueue(time.Minute, time.Now)
	fill(q, 500)
	var mu sync.Mutex
	seen := map[string]int{}
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for {
				j, l, ok := q.Receive()
				if !ok {
					return
				}
				mu.Lock()
				seen[j.ID]++
				mu.Unlock()
				q.Ack(l)
			}
		})
	}
	wg.Wait()
	if len(seen) != 500 || q.Len() != 0 {
		t.Fatalf("seen=%d left=%d", len(seen), q.Len())
	}
	for id, n := range seen {
		if n != 1 {
			t.Fatalf("%s delivered %d times", id, n)
		}
	}
}

func TestExpiredLeaseIsRedeliveredAndStaleAckRejected(t *testing.T) {
	clock := time.Unix(0, 0)
	q := NewQueue(time.Second, func() time.Time { return clock })
	q.Send(Job{ID: "a"})
	_, old, _ := q.Receive()
	if _, _, ok := q.Receive(); ok {
		t.Fatal("leased job must be hidden")
	}
	clock = clock.Add(2 * time.Second)
	j, fresh, ok := q.Receive()
	if !ok || j.Attempts != 2 {
		t.Fatalf("redelivery: ok=%v attempts=%d", ok, j.Attempts)
	}
	if q.Ack(old) || !q.Ack(fresh) || q.Len() != 0 {
		t.Fatal("only the current lease may ack")
	}
}

// Once the lease has run out the job belongs to the queue again, even if no
// other worker has picked it up yet.
func TestAckAfterLeaseExpiryIsRefused(t *testing.T) {
	now := time.Unix(0, 0)
	q := NewQueue(time.Second, func() time.Time { return now })
	q.Send(Job{ID: "j"})
	_, lease, _ := q.Receive()
	now = now.Add(2 * time.Second)
	if q.Ack(lease) || q.Len() != 1 {
		t.Fatal("expired lease was accepted")
	}
}
