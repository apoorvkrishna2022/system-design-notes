// Package repository stores task outputs, the only thing roles share.
package repository

import "sync"

// Outputs maps task id to result.
type Outputs interface {
	Put(task, text string)
	Get(task string) (string, bool)
}

type memory struct {
	mu sync.Mutex
	m  map[string]string
}

// NewMemory returns an empty store.
func NewMemory() Outputs { return &memory{m: map[string]string{}} }

func (r *memory) Put(k, v string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[k] = v
}

func (r *memory) Get(k string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.m[k]
	return v, ok
}
