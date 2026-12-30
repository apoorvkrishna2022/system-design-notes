package transport

import "prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/service"

// Subscription is a standing order processed by a nightly job.
type Subscription struct {
	Customer, SKU string
	Qty           int
}

// RunReorders is the second entry point. It gets every rule for free.
func RunReorders(c *service.Checkout, subs []Subscription) (errs []error) {
	for _, s := range subs {
		_, err := c.PlaceOrder(s.Customer, s.SKU, s.Qty)
		errs = append(errs, err)
	}
	return errs
}
