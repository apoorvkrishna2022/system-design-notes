// Splitter/aggregator: one order, items picked by different warehouses.
package main

import (
	"fmt"
	"sync"
	"time"
)

var warehouses = map[string]string{"book": "pune", "lamp": "delhi", "chair": "mumbai", "pen": "pune"}

const pickTime = 15 * time.Millisecond

func pick(p Part) Result {
	time.Sleep(pickTime)
	return Result{p, warehouses[p.Item]}
}

func main() {
	order := Order{"ord-1", []string{"book", "lamp", "chair", "pen"}}

	start := time.Now()
	for _, p := range Split(order) {
		pick(p)
	}
	fmt.Printf("WITHOUT: pick items one by one: %v\n", time.Since(start).Round(time.Millisecond))

	start = time.Now()
	results := make(chan Result)
	var wg sync.WaitGroup
	for _, p := range Split(order) {
		wg.Go(func() { results <- pick(p) })
	}
	go func() { wg.Wait(); close(results) }()
	agg := NewAggregator(time.Minute)
	for r := range results {
		if s, ok := agg.Add(r, time.Now()); ok {
			fmt.Printf("WITH split/aggregate: %v, items in original order:", time.Since(start).Round(time.Millisecond))
			for _, x := range s.Results {
				fmt.Printf(" %s@%s", x.Item, x.Warehouse)
			}
			fmt.Println()
		}
	}

	fmt.Println("\nA duplicate arrives and one warehouse never answers (simulated clock)")
	now := time.Unix(0, 0)
	agg = NewAggregator(30 * time.Second)
	parts := Split(Order{"ord-2", order.Items})
	for _, i := range []int{3, 0, 0, 1} { // out of order, 0 twice, 2 missing
		_, complete := agg.Add(Result{parts[i], "x"}, now)
		fmt.Printf("  part %d arrived, complete=%v\n", i, complete)
	}
	fmt.Printf("  t=10s expired: %d\n", len(agg.Expire(now.Add(10*time.Second))))
	for _, s := range agg.Expire(now.Add(31 * time.Second)) {
		fmt.Printf("  t=31s %s ships partially: %d items, missing index %v\n", s.OrderID, len(s.Results), s.Missing)
	}
	agg.Add(Result{parts[2], "x"}, now.Add(40*time.Second))
	fmt.Printf("  ignored (1 duplicate + 1 latecomer): %d\n", agg.Ignored)
}
