// Command lock-striping: per-API-key request counters in a gateway.
package main

import (
	"fmt"
	"sync"
	"time"
)

func load(c Counter, key func(int) string) time.Duration {
	start := time.Now()
	var wg sync.WaitGroup
	for i := range 128 {
		wg.Go(func() { c.Inc(key(i), func() { time.Sleep(time.Millisecond) }) })
	}
	wg.Wait()
	return time.Since(start).Round(time.Millisecond)
}

func main() {
	spread := func(i int) string { return fmt.Sprintf("key-%d", i) }
	hot := func(int) string { return "one-big-customer" }
	fmt.Println("WITHOUT: 1 lock,     128 updates, many keys ->", load(NewStriped(1), spread))
	fmt.Println("WITH:    32 stripes, 128 updates, many keys ->", load(NewStriped(32), spread))
	fmt.Println("Limit:   32 stripes, 128 updates, ONE hot key ->", load(NewStriped(32), hot), "(striping cannot split a hot key)")
}
