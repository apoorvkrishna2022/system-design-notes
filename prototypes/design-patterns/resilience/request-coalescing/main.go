// Command request-coalescing handles a popular cache key expiring under load.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

var queries atomic.Int64

func query() (string, error) {
	queries.Add(1)
	time.Sleep(100 * time.Millisecond)
	return "front page", nil
}

func stampede(get func() (string, error)) {
	queries.Store(0)
	var wg sync.WaitGroup
	for range 500 {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = get() }()
	}
	wg.Wait()
}

func main() {
	fmt.Println("== WITHOUT coalescing: 500 requests miss together ==")
	stampede(query)
	fmt.Println("  database queries:", queries.Load())

	fmt.Println("\n== WITH coalescing ==")
	var g Group
	stampede(func() (string, error) {
		v, _, err := g.Do("front-page", query)
		return v, err
	})
	fmt.Println("  database queries:", queries.Load())
}
