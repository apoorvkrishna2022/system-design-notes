// Package repository stores the orders that serve as ground truth.
package repository

import (
	"errors"
	"maps"
	"slices"

	"prototypes/agent-patterns/evals/code-based-checks/internal/domain"
)

// ErrNotFound means no such order.
var ErrNotFound = errors.New("order not found")

// Orders stands for the order database.
type Orders interface {
	Get(id string) (domain.Order, error)
	IDs() []string
}

// Memory is an in-process Orders.
type Memory struct{ m map[string]domain.Order }

// Default holds three demo orders.
func Default() *Memory {
	prices := map[string]int{"PEN": 150, "PAD": 425, "INK": 990}
	order := func(id string, qty map[string]int) domain.Order {
		return domain.Order{ID: id, Qty: qty, Prices: prices}
	}
	return &Memory{map[string]domain.Order{
		"o1": order("o1", map[string]int{"PEN": 4, "PAD": 2}),
		"o2": order("o2", map[string]int{"INK": 3, "PEN": 1}),
		"o3": order("o3", map[string]int{"PAD": 5}),
	}}
}

// Get returns one order.
func (r *Memory) Get(id string) (domain.Order, error) {
	o, ok := r.m[id]
	if !ok {
		return domain.Order{}, ErrNotFound
	}
	return o, nil
}

// IDs lists order ids in a stable order.
func (r *Memory) IDs() []string { return slices.Sorted(maps.Keys(r.m)) }
