// Idempotent consumer: crediting a wallet from an at-least-once queue.
package main

import (
	"fmt"
	"sync"
)

func main() {
	m := TopUp{"msg-1", 500}

	fmt.Println("WITHOUT: the ack is lost twice, so the broker delivers 3 times")
	w := NewWallet()
	for range 3 {
		w.ApplyNaive(m)
	}
	fmt.Printf("  balance=%d, expected 500\n\n", w.Balance())

	fmt.Println("HALF-FIXED: remember IDs, but commit in two steps")
	w = NewWallet()
	fmt.Printf("  delivery 1: %v\n", w.ApplyTwoSteps(m, true))
	fmt.Printf("  delivery 2: %v\n", w.ApplyTwoSteps(m, false))
	fmt.Printf("  balance=%d\n\n", w.Balance())

	fmt.Println("WITH: effect and message ID commit together; 50 concurrent deliveries")
	w = NewWallet()
	var mu sync.Mutex
	applied := 0
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if w.Apply(m) {
				mu.Lock()
				applied++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Printf("  applied %d time(s), balance=%d\n", applied, w.Balance())
}
