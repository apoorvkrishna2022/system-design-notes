// Demo of the Facade pattern: web and mobile clients placing orders.
package main

import (
	"fmt"

	"prototypes/design-patterns/structural/facade/internal/checkout"
	"prototypes/design-patterns/structural/facade/internal/subsystems"
)

// Without a facade each client does the choreography itself. The mobile team's
// copy forgot to release stock when the charge fails.
func mobileWithout(i *subsystems.Inventory, p *subsystems.Payments, o checkout.Order) error {
	if err := i.Reserve(o.SKU, o.Qty); err != nil {
		return err
	}
	_, err := p.Charge(o.Card, o.UnitPrice*int64(o.Qty))
	return err // BUG: the reservation leaks
}

func main() {
	order := checkout.Order{SKU: "kettle", Qty: 1, UnitPrice: 2000, Card: "bad-card", Address: "pune"}

	fmt.Println("WITHOUT facade: 5 kettles in stock, 5 declined cards on mobile")
	inv := subsystems.NewInventory(map[string]int{"kettle": 5})
	pay := subsystems.NewPayments()
	for range 5 {
		mobileWithout(inv, pay, order)
	}
	good := order
	good.Card = "good-card"
	fmt.Printf("  kettles left: %d, money held: %d, paying customer gets: %v\n",
		inv.Left("kettle"), pay.Total(), mobileWithout(inv, pay, good))

	fmt.Println("\nWITH facade: both clients call PlaceOrder")
	inv = subsystems.NewInventory(map[string]int{"kettle": 5})
	pay = subsystems.NewPayments()
	svc := checkout.New(inv, pay, subsystems.Shipping{})
	nowhere := good
	nowhere.Address = "nowhere"
	for _, c := range []struct {
		name string
		o    checkout.Order
	}{{"declined card", order}, {"unshippable", nowhere}, {"happy path", good}} {
		r, err := svc.PlaceOrder(c.o)
		fmt.Printf("  %-13s receipt=%v err=%v\n                stock=%d money held=%d\n",
			c.name, r, err, inv.Left("kettle"), pay.Total())
	}
}
