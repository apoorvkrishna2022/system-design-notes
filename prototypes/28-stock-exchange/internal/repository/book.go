// Package repository holds the exchange's state stores behind small interfaces:
// order books, accounts, the command log and execution history.
package repository

import "prototypes/28-stock-exchange/internal/domain"

// Book stores the resting orders of one symbol in price-time priority: better
// price first, and within a price, first come first served.
type Book interface {
	// Add appends o to the back of its price level.
	Add(o domain.Order)
	// Best returns the order next in line on a side.
	Best(side domain.Side) (domain.Order, bool)
	Get(id uint64) (domain.Order, bool)
	// Reduce takes qty from an order, removing it when nothing is left.
	Reduce(id uint64, qty int64)
	// Depth returns up to n levels from the best price (n <= 0: all).
	Depth(side domain.Side, n int) []domain.Level
	// Orders lists a side in priority order (the L3 view).
	Orders(side domain.Side) []domain.Order
}

// key orders prices so that "smallest" always means "best".
func key(side domain.Side, price int64) int64 {
	if side == domain.Buy {
		return -price
	}
	return price
}
