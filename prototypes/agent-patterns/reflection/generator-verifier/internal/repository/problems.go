// Package repository stores problems and their tests (production: a benchmark
// or CI test store the generator has no read access to).
package repository

import (
	"fmt"

	"prototypes/agent-patterns/reflection/generator-verifier/internal/domain"
)

type Problems interface {
	Get(id string) (domain.Problem, error)
}

type Memory map[string]domain.Problem

func (m Memory) Get(id string) (domain.Problem, error) {
	p, ok := m[id]
	if !ok {
		return p, fmt.Errorf("no problem %q", id)
	}
	return p, nil
}
