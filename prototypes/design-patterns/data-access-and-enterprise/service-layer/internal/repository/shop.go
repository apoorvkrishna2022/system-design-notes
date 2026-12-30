// Package repository stores stock and orders.
package repository

import (
	"sync"

	"prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/domain"
)

type Shop interface {
	Price(sku string) (int64, error)
	// Place reserves stock and records the order atomically.
	Place(o domain.Order) error
	Orders() []domain.Order
}

type Memory struct {
	mu     sync.Mutex
	prices map[string]int64
	stock  map[string]int
	orders []domain.Order
}

func NewMemory(prices map[string]int64, stock map[string]int) *Memory {
	return &Memory{prices: prices, stock: stock}
}

func (m *Memory) Price(sku string) (int64, error) {
	p, ok := m.prices[sku]
	if !ok {
		return 0, domain.ErrNoProduct
	}
	return p, nil
}

func (m *Memory) Place(o domain.Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stock[o.SKU] < o.Qty {
		return domain.ErrOutOfStock
	}
	m.stock[o.SKU] -= o.Qty
	m.orders = append(m.orders, o)
	return nil
}

func (m *Memory) Orders() []domain.Order {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]domain.Order(nil), m.orders...)
}
