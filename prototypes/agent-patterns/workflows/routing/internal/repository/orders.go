// Package repository stores orders. In production this is the orders database.
package repository

import (
	"sync"

	"prototypes/agent-patterns/workflows/routing/internal/domain"
)

// Orders is all the refund route may do with orders.
type Orders interface {
	Refund(customer, orderID string) (domain.Order, error)
}

// Memory is an in-memory Orders.
type Memory struct {
	mu     sync.Mutex
	orders map[string]domain.Order
}

// NewMemory seeds the store.
func NewMemory(seed ...domain.Order) *Memory {
	m := &Memory{orders: map[string]domain.Order{}}
	for _, o := range seed {
		m.orders[o.ID] = o
	}
	return m
}

// Refund checks ownership and state inside one lock, so two concurrent
// requests cannot both refund the same order.
func (m *Memory) Refund(customer, orderID string) (domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.orders[orderID]
	if !ok || o.Customer != customer {
		return domain.Order{}, domain.ErrNotYours // same error: do not reveal other people's orders
	}
	if o.Refunded {
		return o, domain.ErrRefunded
	}
	o.Refunded = true
	m.orders[orderID] = o
	return o, nil
}
