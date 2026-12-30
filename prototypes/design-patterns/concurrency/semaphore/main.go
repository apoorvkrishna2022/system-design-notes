// Command semaphore: protecting a payment provider that allows 5 calls at once.
package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// provider rejects calls beyond its concurrency limit, like a real API.
type provider struct{ inFlight, rejected atomic.Int64 }

func (p *provider) charge() {
	if p.inFlight.Add(1) > 5 {
		p.rejected.Add(1)
	} else {
		time.Sleep(5 * time.Millisecond)
	}
	p.inFlight.Add(-1)
}

func main() {
	ctx := context.Background()
	var bad, good provider
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 50 {
		wg.Go(func() { <-start; bad.charge() })
	}
	close(start)
	wg.Wait()
	fmt.Printf("WITHOUT: 50 concurrent charges -> %d rejected by provider\n", bad.rejected.Load())

	sem := NewSemaphore(5)
	for range 50 {
		wg.Go(func() {
			if sem.Acquire(ctx, 1) != nil {
				return
			}
			defer sem.Release(1)
			good.charge()
		})
	}
	wg.Wait()
	fmt.Printf("WITH:    semaphore(5)          -> %d rejected\n", good.rejected.Load())

	_ = sem.Acquire(ctx, 3) // a heavy bulk refund holds 3 permits
	fmt.Println("Weighted: with 3 held, TryAcquire(3) =", sem.TryAcquire(3), ", TryAcquire(2) =", sem.TryAcquire(2))
	short, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()
	fmt.Println("Waiting with a deadline:", sem.Acquire(short, 1))
}
