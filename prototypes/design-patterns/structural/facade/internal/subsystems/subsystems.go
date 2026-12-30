// Package subsystems holds the services an order touches. Each is in-memory and
// stands for a separate service or database in production.
package subsystems

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrNoStock  = errors.New("out of stock")
	ErrDeclined = errors.New("card declined")
	ErrNoRoute  = errors.New("no courier for that address")
)

type Inventory struct {
	mu    sync.Mutex
	stock map[string]int
}

func NewInventory(stock map[string]int) *Inventory { return &Inventory{stock: stock} }

func (i *Inventory) Reserve(sku string, qty int) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if qty <= 0 || i.stock[sku] < qty {
		return ErrNoStock
	}
	i.stock[sku] -= qty
	return nil
}

func (i *Inventory) Release(sku string, qty int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.stock[sku] += qty
}

func (i *Inventory) Left(sku string) int {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.stock[sku]
}

type Payments struct {
	mu      sync.Mutex
	seq     int
	charged map[string]int64
}

func NewPayments() *Payments { return &Payments{charged: map[string]int64{}} }

func (p *Payments) Charge(card string, amount int64) (string, error) {
	if card == "bad-card" {
		return "", ErrDeclined
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.seq++
	id := fmt.Sprintf("pay_%d", p.seq)
	p.charged[id] = amount
	return id, nil
}

func (p *Payments) Refund(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.charged, id)
}

// Total is the money currently held from customers.
func (p *Payments) Total() (sum int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, v := range p.charged {
		sum += v
	}
	return sum
}

type Shipping struct{}

func (Shipping) Book(address string) (string, error) {
	if address == "nowhere" {
		return "", ErrNoRoute
	}
	return "trk_" + address, nil
}
