// Demo of the Composite pattern: a readiness check tree for a shop API.
package main

import (
	"context"
	"fmt"
	"time"
)

// Without a composite the handler knows the exact shape of the system. The
// replica list was added later and someone only checked the first one.
func readyWithout(ctx context.Context, primary Probe, replicas []Probe) Status {
	if primary.Run(ctx).Status != Up {
		return Down
	}
	return replicas[0].Run(ctx).Status // BUG: a dead replica 0 takes us down
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	const lat = 30 * time.Millisecond

	primary := fake("primary", lat, false)
	replicas := []Probe{fake("replica-1", lat, true), fake("replica-2", lat, false)}

	fmt.Println("WITHOUT composite: one replica of two is dead")
	fmt.Println("  service reports:", readyWithout(ctx, primary, replicas))

	tree := Group{Name: "shop-api", Policy: All, Children: []Check{
		Group{Name: "database", Policy: All, Children: []Check{
			primary,
			Group{Name: "replicas", Policy: Any, Children: []Check{replicas[0], replicas[1]}},
		}},
		fake("payment-gateway", lat, false),
		Group{Name: "extras", Policy: Optional, Children: []Check{
			fake("recommendations", time.Second, false), // hangs
		}},
	}}

	fmt.Println("\nWITH composite: same failure, plus a hanging optional service")
	fresh, stop := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer stop()
	start := time.Now()
	r := tree.Run(fresh)
	fmt.Print(Render(r, 0))
	fmt.Printf("  checked in %v (bounded by the 200ms deadline)\n", time.Since(start).Round(10*time.Millisecond))
}
