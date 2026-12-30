package main

// Checkout is the mediator: the whole workflow is readable in one switch, and
// the components stay reusable because none of them knows the others.
type Checkout struct {
	Inventory *Inventory
	Payments  *Payments
	Shipping  *Shipping
	Mail      *Mail
	Trace     []Event
}

func NewCheckout(stock int) *Checkout {
	c := &Checkout{Shipping: &Shipping{}, Mail: &Mail{}}
	c.Inventory = &Inventory{Stock: stock, m: c}
	c.Payments = &Payments{m: c}
	return c
}

// Place starts the workflow. Single goroutine: a server would serialise per order.
func (c *Checkout) Place(o *Order) { c.Notify(Placed, o) }

func (c *Checkout) Notify(e Event, o *Order) {
	c.Trace = append(c.Trace, e)
	switch e {
	case Placed:
		c.Inventory.Reserve(o)
	case OutOfStock:
		o.Status = "rejected"
		c.Mail.Send(o, "out of stock")
	case Reserved:
		c.Payments.Charge(o)
	case ChargeFailed:
		c.Inventory.Release(o) // compensation lives here, not inside Payments
		o.Status = "payment-failed"
		c.Mail.Send(o, "please update your card")
	case Charged:
		o.Status = "paid"
		c.Shipping.Ship(o)
		c.Mail.Send(o, "on its way")
	}
}
