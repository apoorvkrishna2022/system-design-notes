// Materialized view: a seller dashboard over a large sales table.
package main

import (
	"fmt"
	"time"
)

func main() {
	repo := &SalesRepository{}
	products := []string{"kettle", "toaster", "mixer"}
	for i := range 300000 {
		repo.Insert(Sale{Product: products[i%3], Qty: 1, PriceP: 100})
	}
	start := time.Now()
	stats, scanned := repo.ComputeStats()
	fmt.Printf("WITHOUT view: %+v  scanned %d rows in %v, on every page load\n", stats["kettle"], scanned, time.Since(start).Round(time.Microsecond))

	view := repo.Materialize()
	start = time.Now()
	got := view.Get("kettle")
	fmt.Printf("WITH view:    %+v  one lookup in %v\n", got, time.Since(start))

	repo.Insert(Sale{Product: "kettle", Qty: 5, PriceP: 100})
	repo.Insert(Sale{Product: "kettle", Qty: 1, PriceP: 100, Cancellation: true})
	fmt.Printf("after a sale and a cancellation: %+v\n", view.Get("kettle"))
	stats, _ = repo.ComputeStats()
	fmt.Println("view matches a full recompute:", stats["kettle"] == view.Get("kettle"))
}
