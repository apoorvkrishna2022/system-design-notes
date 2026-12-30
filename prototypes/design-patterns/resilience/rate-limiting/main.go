// Command rate-limiting protects an SMS-sending API from a greedy client.
package main

import (
	"fmt"
	"time"
)

func burst(l Limiter, client string, n int) (ok int) {
	for range n {
		if l == nil || l.Allow(client) {
			ok++
		}
	}
	return ok
}

// sleepToBoundary waits until shortly before the next window boundary.
func sleepToBoundary(size, before time.Duration) {
	d := time.Until(time.Now().Truncate(size).Add(size)) - before
	if d < 0 {
		d += size
	}
	time.Sleep(d)
}

func main() {
	fmt.Println("== WITHOUT a limit ==")
	fmt.Printf("  greedy client: %d/1000 SMS sent (you pay for each)\n", burst(nil, "greedy", 1000))

	const size = 500 * time.Millisecond
	fmt.Println("\n== fixed window, 10 per 500ms: the boundary flaw ==")
	fw := NewFixedWindow(10, size)
	sleepToBoundary(size, 50*time.Millisecond)
	a := burst(fw, "greedy", 100)
	time.Sleep(100 * time.Millisecond)
	b := burst(fw, "greedy", 100)
	fmt.Printf("  %d before + %d after the boundary = %d within ~100ms\n", a, b, a+b)

	fmt.Println("\n== token bucket, 20/s, burst 10 (same average rate) ==")
	tb := NewTokenBucket(20, 10)
	a = burst(tb, "greedy", 100)
	time.Sleep(100 * time.Millisecond)
	b = burst(tb, "greedy", 100)
	fmt.Printf("  %d at once + %d after 100ms (only the refill)\n", a, b)
	fmt.Printf("  another client is unaffected: %d/5 allowed\n", burst(tb, "polite", 5))
}
