// Package repository stores tasks on the server side.
package repository

import (
	"fmt"
	"slices"
	"sync"

	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/domain"
)

// Tasks is the task store. Update is atomic, so two concurrent messages cannot
// both claim the same waiting task.
type Tasks interface {
	Create() domain.Task
	Get(id string) (domain.Task, error)
	Update(id string, change func(*domain.Task) error) (domain.Task, error)
}

type memory struct {
	mu sync.Mutex
	m  map[string]domain.Task
}

// NewMemory returns an empty store. IDs are sequential for readable traces;
// a real server needs unguessable IDs and per-caller access control.
func NewMemory() Tasks { return &memory{m: map[string]domain.Task{}} }

func clone(t domain.Task) domain.Task {
	t.History, t.Artifacts = slices.Clone(t.History), slices.Clone(t.Artifacts)
	return t
}

func (r *memory) Create() domain.Task {
	r.mu.Lock()
	defer r.mu.Unlock()
	t := domain.Task{ID: fmt.Sprintf("task-%d", len(r.m)+1), Status: domain.Status{State: domain.Submitted}}
	r.m[t.ID] = t
	return t
}

func (r *memory) Get(id string) (domain.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.m[id]
	if !ok {
		return t, domain.ErrTaskNotFound
	}
	return clone(t), nil
}

func (r *memory) Update(id string, change func(*domain.Task) error) (domain.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.m[id]
	if !ok {
		return t, domain.ErrTaskNotFound
	}
	t = clone(t)
	if err := change(&t); err != nil {
		return domain.Task{}, err
	}
	r.m[id] = t
	return clone(t), nil
}
