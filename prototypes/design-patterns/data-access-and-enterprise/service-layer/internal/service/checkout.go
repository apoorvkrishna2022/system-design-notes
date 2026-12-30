// Package service is the application's boundary: one method per use case.
// Every entry point (HTTP, cron, CLI, queue consumer) calls it.
package service

import (
	"prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/domain"
	"prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/repository"
)

const FraudLimitCents = 100_000

type Checkout struct {
	shop   repository.Shop
	notify func(customer, msg string)
}

func NewCheckout(shop repository.Shop, notify func(string, string)) *Checkout {
	return &Checkout{shop: shop, notify: notify}
}

// PlaceOrder orchestrates the use case: validate, price on the server, apply
// policy, persist, then notify.
func (c *Checkout) PlaceOrder(customer, sku string, qty int) (domain.Order, error) {
	var o domain.Order
	if qty <= 0 {
		return o, domain.ErrBadRequest
	}
	price, err := c.shop.Price(sku)
	if err != nil {
		return o, err
	}
	// Compare by division so a huge qty cannot overflow the multiplication.
	if int64(qty) > FraudLimitCents/price {
		return o, domain.ErrOverLimit
	}
	o = domain.Order{Customer: customer, SKU: sku, Qty: qty, Cents: price * int64(qty)}
	if err := c.shop.Place(o); err != nil {
		return domain.Order{}, err
	}
	c.notify(customer, "order confirmed: "+sku)
	return o, nil
}
