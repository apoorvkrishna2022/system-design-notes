package repository

import (
	"fmt"
	"sync"

	"prototypes/26-payment-system/internal/domain"
)

// OrderRepository stores payment events and their orders.
type OrderRepository interface {
	// Create inserts all orders of a checkout or none of them.
	Create(checkoutID string, orders []domain.Order) error
	Get(id string) (domain.Order, bool)
	Save(o domain.Order)
	List() []domain.Order
	ByCheckout(checkoutID string) []domain.Order
}

// MemoryOrders stands for the payment_events and payment_orders tables.
type MemoryOrders struct {
	mu     sync.Mutex
	orders map[string]domain.Order
	ids    []string // insertion order, for stable output
	events map[string][]string
}

var _ OrderRepository = (*MemoryOrders)(nil)

// NewMemoryOrders returns an empty table.
func NewMemoryOrders() *MemoryOrders {
	return &MemoryOrders{orders: map[string]domain.Order{}, events: map[string][]string{}}
}

// Create enforces both primary keys inside one "transaction".
func (r *MemoryOrders) Create(checkoutID string, orders []domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.events[checkoutID]; ok {
		return fmt.Errorf("checkout_id %s %w", checkoutID, domain.ErrDuplicate)
	}
	batch := map[string]bool{}
	for _, o := range orders {
		if _, ok := r.orders[o.ID]; ok || batch[o.ID] {
			return fmt.Errorf("payment_order_id %s %w", o.ID, domain.ErrDuplicate)
		}
		batch[o.ID] = true
	}
	for _, o := range orders {
		r.orders[o.ID] = o
		r.ids = append(r.ids, o.ID)
		r.events[checkoutID] = append(r.events[checkoutID], o.ID)
	}
	return nil
}

// Get returns a copy of one row.
func (r *MemoryOrders) Get(id string) (domain.Order, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	o, ok := r.orders[id]
	return o, ok
}

// Save updates a row.
func (r *MemoryOrders) Save(o domain.Order) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[o.ID] = o
}

// List returns all rows in insertion order.
func (r *MemoryOrders) List() (out []domain.Order) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range r.ids {
		out = append(out, r.orders[id])
	}
	return
}

// ByCheckout returns the orders of one payment event.
func (r *MemoryOrders) ByCheckout(checkoutID string) (out []domain.Order) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range r.events[checkoutID] {
		out = append(out, r.orders[id])
	}
	return
}
