// Command hedged-requests cuts the latency tail of reads from a replicated store.
package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

var sent atomic.Int64

// replica answers in 5ms, but 4% of the time it stalls (GC pause, busy disk).
func replica(latency time.Duration) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		sent.Add(1)
		select {
		case <-time.After(latency):
			return "profile", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

func run(hedgeDelay time.Duration) {
	sent.Store(0)
	r := rand.New(rand.NewPCG(7, 7))
	pick := func() time.Duration {
		if r.IntN(100) < 4 {
			return 200 * time.Millisecond
		}
		return 5 * time.Millisecond
	}
	const n = 1000
	lat := make([]time.Duration, n)
	var wg sync.WaitGroup
	for i := range n {
		a, b := replica(pick()), replica(pick())
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			calls := []func(context.Context) (string, error){a}
			if hedgeDelay > 0 {
				calls = append(calls, b)
			}
			_, _ = Hedge(context.Background(), hedgeDelay, calls...)
			lat[i] = time.Since(start)
		}()
	}
	wg.Wait()
	slices.Sort(lat)
	ms := func(d time.Duration) time.Duration { return d.Round(time.Millisecond) }
	fmt.Printf("  p50=%v p99=%v max=%v backend calls=%d for %d reads\n",
		ms(lat[n/2]), ms(lat[n*99/100]), ms(lat[n-1]), sent.Load(), n)
}

func main() {
	fmt.Println("== WITHOUT hedging ==")
	run(0)
	fmt.Println("\n== WITH a hedge after 30ms (above the normal latency) ==")
	run(30 * time.Millisecond)
}
