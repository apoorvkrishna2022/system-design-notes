// Mediator: an order checkout where services coordinate through one hub.
package main

import "fmt"

// WITHOUT: inventory calls payments directly, payments is expected to call
// back on failure. The dependencies are a web, and this path forgot to.
type naiveInventory struct {
	stock int
	pay   *naivePayments
}
type naivePayments struct {
	inv *naiveInventory // back-reference: a cycle
}

func (i *naiveInventory) order(o *Order) error {
	i.stock -= o.Qty
	return i.pay.charge(o)
}

func (p *naivePayments) charge(o *Order) error {
	if o.Card == "expired" {
		return errDeclined // forgot p.inv.release(o)
	}
	return nil
}

func main() {
	fmt.Println("== WITHOUT: services call each other ==")
	inv := &naiveInventory{stock: 5}
	inv.pay = &naivePayments{inv: inv}
	err := inv.order(&Order{ID: "o1", Qty: 2, Card: "expired"})
	fmt.Printf("err=%v, stock now %d of 5  <- 2 units stuck reserved forever\n", err, inv.stock)

	fmt.Println("\n== WITH: mediator ==")
	c := NewCheckout(5)
	for _, o := range []*Order{
		{ID: "o1", Qty: 2, Card: "expired"},
		{ID: "o2", Qty: 3, Card: "visa"},
		{ID: "o3", Qty: 9, Card: "visa"},
	} {
		c.Trace = nil
		c.Place(o)
		fmt.Printf("%s status=%-15s stock=%d flow=%v\n", o.ID, o.Status, c.Inventory.Stock, c.Trace)
	}
	fmt.Println("shipped:", c.Shipping.Shipped)
	for _, m := range c.Mail.Sent {
		fmt.Println("mail ->", m)
	}
}
