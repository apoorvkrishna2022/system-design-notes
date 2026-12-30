// CQRS: order intake and the "top customers" dashboard use different models.
package main

import (
	"fmt"
	"log"
)

func main() {
	w, r := NewWriteModel(), NewReadModel()
	names := []string{"asha", "ravi", "meena"}
	for i := range 3000 {
		if err := w.PlaceOrder(OrderPlaced{fmt.Sprint(i), names[i%3], 100 + i%3*50}); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Println("WITHOUT CQRS: every dashboard view scans and aggregates the", len(w.Since(0)), "order rows.")
	fmt.Println("WITH CQRS:")
	fmt.Println("   command rejected:", w.PlaceOrder(OrderPlaced{"0", "asha", 100}))
	fmt.Println("   query before sync (stale):", r.TopCustomers(2))
	fmt.Println("   events applied:", r.Sync(w))
	fmt.Println("   query after sync:", r.TopCustomers(2))
	if err := w.PlaceOrder(OrderPlaced{"new", "asha", 999999}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("   new write, not yet visible:", r.TopCustomers(1))
	r.Sync(w)
	fmt.Println("   eventually:", r.TopCustomers(1))
}
