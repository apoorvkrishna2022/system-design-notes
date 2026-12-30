package service

import (
	"time"

	"prototypes/22-hotel-reservation/internal/domain"
)

// Rates is the rate service: prices change per date and rise as the hotel fills.
type Rates struct{}

func (Rates) Price(date string, inv domain.Inventory) int {
	price := 100
	if d, err := time.Parse(time.DateOnly, date); err == nil &&
		(d.Weekday() == time.Friday || d.Weekday() == time.Saturday) {
		price = 130
	}
	if inv.Total > 0 {
		price += price * inv.Reserved / inv.Total / 2
	}
	return price
}
