// Command pipeline: streaming a payment settlement file through stages.
package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

func sample(n int) []string {
	cur := []string{"USD", "EUR", "GBP"}
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("p%d,%d,%s", i, 100+i%50, cur[i%3])
	}
	lines[1] = "garbage"
	return lines
}

// leakySource has no cancellation: it blocks forever once nobody reads.
func leakySource(lines []string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, l := range lines {
			out <- l
		}
	}()
	return out
}

func main() {
	lines := sample(10_000)

	before := runtime.NumGoroutine()
	for range 100 {
		<-leakySource(lines) // caller reads one row, then returns
	}
	time.Sleep(10 * time.Millisecond)
	fmt.Printf("WITHOUT cancellation: 100 early exits left %d goroutines stuck\n", runtime.NumGoroutine()-before)

	before = runtime.NumGoroutine()
	for range 100 {
		ctx, cancel := context.WithCancel(context.Background())
		var wg sync.WaitGroup
		<-Settlement(ctx, &wg, lines)
		cancel()
		wg.Wait() // proof that every stage really exited
	}
	time.Sleep(10 * time.Millisecond)
	fmt.Printf("WITH cancellation:    100 early exits left %d goroutines stuck\n", runtime.NumGoroutine()-before)

	var wg sync.WaitGroup
	var total int64
	count := 0
	for p := range Settlement(context.Background(), &wg, lines) {
		total += p.Cents
		count++
	}
	wg.Wait()
	fmt.Printf("Full file: %d/%d rows settled, total $%d.%02d, one row in flight per stage\n",
		count, len(lines), total/100, total%100)
}
