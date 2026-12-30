// Command backpressure connects a fast log producer to a slow indexer.
package main

import (
	"fmt"
	"time"
)

func run(capacity int) {
	q := NewQueue[[]byte](capacity)
	done := make(chan int)
	go func() { // slow consumer
		n := 0
		for {
			if _, ok := q.Get(); !ok {
				done <- n
				return
			}
			time.Sleep(200 * time.Microsecond)
			n++
		}
	}()
	start := time.Now()
	for range 2000 {
		_ = q.Put(make([]byte, 1024))
	}
	produced := time.Since(start)
	q.Close()
	n := <-done
	fmt.Printf("  producer took %v, consumer handled %d, peak queue %d items (~%d KiB)\n",
		produced.Round(time.Millisecond), n, q.Peak, q.Peak)
}

func main() {
	fmt.Println("== WITHOUT backpressure: unbounded queue ==")
	run(0)
	fmt.Println("  memory grows with the speed gap; with endless input this ends in OOM")
	fmt.Println("\n== WITH backpressure: capacity 50, producer blocks ==")
	run(50)

	fmt.Println("\n== or refuse instead of blocking ==")
	q := NewQueue[int](3)
	for i := range 5 {
		fmt.Printf("  TryPut(%d): %v\n", i, q.TryPut(i))
	}
}
