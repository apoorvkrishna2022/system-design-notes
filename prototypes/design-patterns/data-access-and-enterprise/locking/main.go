// Demo of optimistic and pessimistic locking on seat booking.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// contend runs n bookers for one seat and counts the winners.
func contend(n int, book func(user string) error) (winners int64) {
	var wg sync.WaitGroup
	var won atomic.Int64
	for i := range n {
		wg.Go(func() {
			if book(fmt.Sprintf("user%d", i)) == nil {
				won.Add(1)
			}
		})
	}
	wg.Wait()
	return won.Load()
}

func main() {
	fmt.Println("WITHOUT: check then write")
	s := NewSeats()
	seenByAda, seenByBo := s.Read("A1"), s.Read("A1") // both before either writes
	sold := 0
	for _, c := range []struct {
		user string
		seen Seat
	}{{"ada", seenByAda}, {"bo", seenByBo}} {
		if c.seen.Holder == "" {
			s.Write("A1", c.user)
			sold++
		}
	}
	fmt.Printf("  tickets sold for one seat: %d, row says %q\n", sold, s.Read("A1").Holder)

	fmt.Println("OPTIMISTIC: same interleaving, version check")
	s = NewSeats()
	attempts, err := BookOptimistic(s, "A1", "bo", func() {
		_ = s.CompareAndSwap("A1", 0, "ada") // ada commits while bo is deciding
	})
	fmt.Printf("  bo: attempts=%d err=%v, holder=%s\n", attempts, err, s.Read("A1").Holder)
	s = NewSeats()
	var total atomic.Int64
	w := contend(100, func(u string) error {
		n, err := BookOptimistic(s, "A2", u, func() { time.Sleep(time.Millisecond) })
		total.Add(int64(n))
		return err
	})
	fmt.Printf("  100 concurrent bookers: winners=%d, reads=%d (retries are the cost)\n", w, total.Load())

	fmt.Println("PESSIMISTIC: lock first, then decide")
	s = NewSeats()
	m := NewLockManager(time.Now)
	start := time.Now()
	w = contend(100, func(u string) error { return BookPessimistic(context.Background(), m, s, "A3", u) })
	fmt.Printf("  100 concurrent bookers: winners=%d in %v\n", w, time.Since(start).Round(time.Microsecond))

	fmt.Println("Paused lock holder: the lease expires, the fencing token protects the row")
	now := time.Now()
	m = NewLockManager(func() time.Time { return now })
	s = NewSeats()
	old, _ := m.TryAcquire("A4", "ada", time.Second)
	now = now.Add(2 * time.Second) // ada stalls (GC pause, network)
	fresh, _ := m.TryAcquire("A4", "bo", time.Second)
	fmt.Println("  bo writes:", s.WriteFenced("A4", "bo", fresh))
	err = s.WriteFenced("A4", "ada", old)
	fmt.Println("  ada wakes up and writes:", err, "| stale:", errors.Is(err, ErrStale))
}
