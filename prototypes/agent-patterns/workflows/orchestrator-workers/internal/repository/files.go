// Package repository holds the project the workers edit. In production this is
// a git checkout; here it is a map, so nothing on disk can be touched.
package repository

import (
	"errors"
	"maps"
	"slices"
	"sync"
)

// ErrNotFound means the project has no such file.
var ErrNotFound = errors.New("file not found")

// Files is a small project.
type Files interface {
	List() []string
	Read(path string) (string, error)
	// Commit replaces several files at once: all of them or none.
	Commit(changes map[string]string) error
}

// Memory is an in-memory Files.
type Memory struct {
	mu    sync.RWMutex
	files map[string]string
}

// NewMemory copies the seed.
func NewMemory(seed map[string]string) *Memory { return &Memory{files: maps.Clone(seed)} }

// List returns the paths in a stable order.
func (m *Memory) List() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.Sorted(maps.Keys(m.files))
}

// Read returns one file.
func (m *Memory) Read(path string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.files[path]
	if !ok {
		return "", ErrNotFound
	}
	return c, nil
}

// Commit only overwrites existing files.
func (m *Memory) Commit(changes map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for p := range changes {
		if _, ok := m.files[p]; !ok {
			return ErrNotFound
		}
	}
	maps.Copy(m.files, changes)
	return nil
}
