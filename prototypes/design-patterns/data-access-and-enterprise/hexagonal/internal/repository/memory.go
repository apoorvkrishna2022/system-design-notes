// Package repository is a driven adapter for port.Repository.
package repository

import (
	"sync"

	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/domain"
)

type Memory struct {
	mu sync.Mutex
	m  map[string]domain.Payment
}

func NewMemory() *Memory { return &Memory{m: map[string]domain.Payment{}} }

func (r *Memory) Find(key string) (domain.Payment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.m[key]
	if !ok {
		return p, domain.ErrNotFound
	}
	return p, nil
}

func (r *Memory) Save(p domain.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[p.Key] = p
	return nil
}
