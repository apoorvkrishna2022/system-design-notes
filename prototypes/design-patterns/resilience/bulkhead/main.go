// Command bulkhead isolates checkout from a hung recommendation service.
package main

import (
	"errors"
	"fmt"
	"sync"
)

// scenario sends 50 recommendation calls that hang, then 20 payments.
func scenario(recs, pay *Bulkhead) (hung, rejectedRecs, paid int) {
	release := make(chan struct{}) // closed at the end: the "hang" finally ends
	var (
		wg      sync.WaitGroup
		started = make(chan bool)
	)
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := recs.TryDo(func() error {
				started <- true
				<-release
				return nil
			})
			if errors.Is(err, ErrFull) {
				started <- false
			}
		}()
	}
	for range 50 { // wait until every call is either stuck or rejected
		if <-started {
			hung++
		} else {
			rejectedRecs++
		}
	}
	for range 20 {
		if pay.TryDo(func() error { return nil }) == nil {
			paid++
		}
	}
	close(release)
	wg.Wait()
	return hung, rejectedRecs, paid
}

func main() {
	fmt.Println("== WITHOUT bulkheads: one pool of 20 workers for everything ==")
	shared := New(20)
	h, r, p := scenario(shared, shared)
	fmt.Printf("  recommendation calls stuck=%d rejected=%d; payments succeeded=%d/20\n", h, r, p)

	fmt.Println("\n== WITH bulkheads: 5 slots for recommendations, 15 for payments ==")
	h, r, p = scenario(New(5), New(15))
	fmt.Printf("  recommendation calls stuck=%d rejected=%d; payments succeeded=%d/20\n", h, r, p)
}
