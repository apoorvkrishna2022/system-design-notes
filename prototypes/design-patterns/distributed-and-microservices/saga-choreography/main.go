// Choreographed saga: services coordinate only through events.
package main

import (
	"fmt"
	"strings"
)

func wire(stock int, declined ...string) (*Bus, *Orders, *Inventory) {
	b := NewBus()
	inv := &Inventory{Stock: stock}
	pay := &Payments{Declined: map[string]bool{}}
	for _, id := range declined {
		pay.Declined[id] = true
	}
	ord := &Orders{Status: map[string]string{}}
	inv.Register(b)
	pay.Register(b)
	ord.Register(b)
	return b, ord, inv
}

func main() {
	fmt.Println("WITHOUT events the order service would call inventory and payment directly and own their failures.")
	fmt.Println("WITH choreography it only announces what happened:")
	b, ord, inv := wire(1, "o1")
	for _, id := range []string{"o1", "o2", "o3"} {
		b.Trace = nil
		ord.Place(b, id)
		b.Drain()
		fmt.Printf("   %s: %s\n       => %s (stock left %d)\n", id, strings.Join(b.Trace, " -> "), ord.Status[id], inv.Stock)
	}
}
