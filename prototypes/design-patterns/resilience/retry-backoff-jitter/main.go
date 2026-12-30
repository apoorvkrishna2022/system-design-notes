// Command retry-backoff-jitter delivers webhooks to a flaky receiver.
package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

// peak simulates (in virtual time) 1000 clients that all fail at t=0 and keep
// failing, and returns the busiest 10ms window among their retries.
func peak(p Policy) int {
	r := rand.New(rand.NewPCG(1, 2))
	buckets := map[time.Duration]int{}
	worst := 0
	for range 1000 {
		var at time.Duration
		for n := range p.Attempts - 1 {
			at += p.Delay(n, r.Int64N)
			b := at / (10 * time.Millisecond)
			buckets[b]++
			worst = max(worst, buckets[b])
		}
	}
	return worst
}

func main() {
	ctx := context.Background()
	calls := 0
	flaky := func(context.Context) error {
		calls++
		if calls < 3 {
			return errors.New("503 service unavailable")
		}
		return nil
	}

	fmt.Println("== WITHOUT retry: one blip loses the webhook ==")
	fmt.Println("  result:", flaky(ctx))

	fmt.Println("\n== WITH retry ==")
	calls = 0
	p := Policy{Attempts: 4, Base: 10 * time.Millisecond, Cap: 80 * time.Millisecond, Jitter: true}
	err := p.Do(ctx, flaky)
	fmt.Printf("  result: %v after %d calls\n", err, calls)

	fmt.Println("\n== permanent errors are not retried ==")
	calls = 0
	err = p.Do(ctx, func(context.Context) error { calls++; return Permanent{errors.New("400 bad payload")} })
	fmt.Printf("  %v after %d call\n", err, calls)

	fmt.Println("\n== 1000 clients fail together: busiest 10ms window of retries ==")
	sim := Policy{Attempts: 5, Base: 100 * time.Millisecond, Cap: 100 * time.Millisecond}
	fmt.Printf("  fixed delay:            %4d\n", peak(sim))
	sim.Cap = 2 * time.Second
	fmt.Printf("  exponential, no jitter: %4d  (bigger gaps, same stampede)\n", peak(sim))
	sim.Jitter = true
	fmt.Printf("  exponential + jitter:   %4d\n", peak(sim))

	fmt.Println("\n== total outage, 200 requests: how many calls hit the receiver? ==")
	for _, budget := range []*Budget{nil, NewBudget(0.1, 10)} {
		hits := 0
		down := Policy{Attempts: 4, Budget: budget}
		for range 200 {
			_ = down.Do(ctx, func(context.Context) error { hits++; return errors.New("down") })
		}
		fmt.Printf("  budget=%-5v calls=%d\n", budget != nil, hits)
	}
}
