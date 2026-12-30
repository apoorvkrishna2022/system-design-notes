// Command producer-consumer: order events waiting to be emailed.
package main

import (
	"fmt"
	"sync"
	"time"
)

func run(capacity, orders int) (peak int, elapsed time.Duration) {
	q := NewBoundedQueue[int](capacity)
	start := time.Now()
	var wg sync.WaitGroup
	wg.Go(func() { // slow consumer: the email provider
		for {
			if _, ok := q.Get(); !ok {
				return
			}
			time.Sleep(200 * time.Microsecond)
		}
	})
	for i := range orders { // fast producer: checkout
		_ = q.Put(i)
		peak = max(peak, q.Len())
	}
	q.Close()
	wg.Wait()
	return peak, time.Since(start).Round(time.Millisecond)
}

func main() {
	const orders = 1000
	peak, d := run(orders, orders) // capacity >= input behaves like unbounded
	fmt.Printf("WITHOUT a bound: backlog peaked at %d of %d events (memory grows with traffic), %v\n", peak, orders, d)
	peak, d = run(16, orders)
	fmt.Printf("WITH bound 16:   backlog peaked at %d; producer is slowed to consumer speed, %v\n", peak, d)
}
