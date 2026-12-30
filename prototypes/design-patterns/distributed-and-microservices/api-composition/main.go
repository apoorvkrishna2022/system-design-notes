// API composition: "my orders" needs data owned by two services, so there is
// no SQL join; the composer joins in memory.
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx := context.Background()
	orders := []Order{{"o1", "r1"}, {"o2", "r2"}, {"o3", "r1"}, {"o4", "r2"}, {"o5", "r1"}, {"o6", "r1"}}
	r := &Restaurants{Names: map[string]string{"r1": "Dosa Corner", "r2": "Noodle Bar"}, Latency: 20 * time.Millisecond}

	for _, v := range []struct {
		label string
		f     func(context.Context, []Order, *Restaurants) []OrderView
	}{{"WITHOUT batching (N+1)", ComposeNaive}, {"WITH batched composition", ComposeBatched}} {
		r.Calls.Store(0)
		start := time.Now()
		views := v.f(ctx, orders, r)
		fmt.Printf("%-26s %d calls, %v, first row %v\n", v.label, r.Calls.Load(), time.Since(start).Round(time.Millisecond), views[0])
	}

	sleep := func() { time.Sleep(30 * time.Millisecond) }
	start := time.Now()
	sleep()
	sleep()
	sleep()
	fmt.Println("3 independent calls in sequence:", time.Since(start).Round(time.Millisecond))
	start = time.Now()
	Parallel(sleep, sleep, sleep)
	fmt.Println("3 independent calls in parallel:", time.Since(start).Round(time.Millisecond))

	r.Down = true
	fmt.Println("dependency down, degraded answer:", ComposeBatched(ctx, orders[:2], r))
}
