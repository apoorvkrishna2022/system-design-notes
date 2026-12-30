// Command fan-out-fan-in: a travel price search across several suppliers.
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ms := time.Millisecond
	ss := []Supplier{
		{"airA", 42000, 80 * ms}, {"airB", 39900, 120 * ms}, {"airC", 45000, 60 * ms},
		{"airD", 41000, 100 * ms}, {"slowAir", 30000, 2 * time.Second},
	}

	start := time.Now()
	got := Sequential(context.Background(), ss[:4])
	fmt.Printf("WITHOUT: sequential, 4 suppliers -> %d offers in %v (sum of latencies)\n", len(got), time.Since(start).Round(ms))

	ctx, cancel := context.WithTimeout(context.Background(), 200*ms)
	defer cancel()
	start = time.Now()
	offers, missed := Search(ctx, ss)
	fmt.Printf("WITH:    fan-out, 5 suppliers    -> %d offers in %v, %d missed the 200ms deadline\n",
		len(offers), time.Since(start).Round(ms), missed)
	for _, o := range offers {
		fmt.Printf("         %-5s $%d.%02d\n", o.Supplier, o.Cents/100, o.Cents%100)
	}
}
