// Demo of the Decorator pattern: retry, cache and metrics stacked around a
// flaky pricing client.
package main

import (
	"context"
	"fmt"
	"time"
)

func load(src PriceSource, n int) (failed int) {
	for i := range n {
		sku := []string{"tea", "coffee", "sugar"}[i%3]
		if _, err := src.Price(context.Background(), sku); err != nil {
			failed++
		}
	}
	return failed
}

func main() {
	const n = 30

	fmt.Println("WITHOUT decorators: callers hit the flaky service directly")
	raw := &Flaky{}
	fmt.Printf("  %d requests: %d failed, %d remote calls\n", n, load(raw, n), raw.Hits)

	fmt.Println("\nWITH decorators: measure -> cache -> retry -> measure -> service")
	remote := &Flaky{}
	var outer, inner Stats
	src := Wrap(remote,
		Measure(&outer), // what our callers experience
		Cache(time.Minute, time.Now),
		Retry(3, time.Millisecond),
		Measure(&inner), // what the dependency actually does
	)
	fmt.Printf("  %d requests: %d failed, %d remote calls\n", n, load(src, n), remote.Hits)
	oc, oe := outer.Snapshot()
	ic, ie := inner.Snapshot()
	fmt.Printf("  outer metrics: %d calls, %d errors\n  inner metrics: %d calls, %d errors\n", oc, oe, ic, ie)

	fmt.Println("\nOrder matters: move the only meter outside or inside retry")
	for _, inside := range []bool{false, true} {
		var s Stats
		ds := []Decorator{Measure(&s), Retry(3, time.Millisecond)}
		if inside {
			ds[0], ds[1] = ds[1], ds[0]
		}
		load(Wrap(&Flaky{}, ds...), 10)
		c, e := s.Snapshot()
		fmt.Printf("  meter inside retry=%-5v sees %d calls, %d errors\n", inside, c, e)
	}
}
