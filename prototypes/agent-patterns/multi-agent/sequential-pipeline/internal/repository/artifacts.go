// Package repository stores each stage's accepted output, so a rerun resumes
// after the last good stage instead of paying again.
package repository

import "sync"

// Artifacts is keyed by run and stage. Production: object storage or a table.
type Artifacts interface {
	Get(run, stage string) (string, bool)
	Put(run, stage, value string)
}

type memory struct {
	mu sync.Mutex
	m  map[[2]string]string
}

// NewMemory returns an in-memory store.
func NewMemory() Artifacts { return &memory{m: map[[2]string]string{}} }

func (r *memory) Get(run, stage string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.m[[2]string{run, stage}]
	return v, ok
}

func (r *memory) Put(run, stage, value string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[[2]string{run, stage}] = value
}
