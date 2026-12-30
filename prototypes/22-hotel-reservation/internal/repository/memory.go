package repository

import (
	"sync"

	"prototypes/22-hotel-reservation/internal/domain"
)

// Hotels is static data: cache it as aggressively as you like.
type Hotels map[string]domain.Hotel

func (h Hotels) Hotel(id string) (domain.Hotel, error) {
	v, ok := h[id]
	if !ok {
		return v, domain.ErrNotFound
	}
	return v, nil
}

// MemoryPayments stands in for the payment service's own database.
type MemoryPayments struct {
	mu      sync.Mutex
	charges map[string]int
}

func NewMemoryPayments() *MemoryPayments { return &MemoryPayments{charges: map[string]int{}} }

func (p *MemoryPayments) Record(id string, amount int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, done := p.charges[id]; !done {
		p.charges[id] = amount
	}
}

func (p *MemoryPayments) Remove(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.charges, id)
}

func (p *MemoryPayments) Exists(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.charges[id]
	return ok
}
