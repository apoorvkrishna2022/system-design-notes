// Package memory is a driver that registers itself when imported.
package memory

import (
	"errors"
	"sync"

	"prototypes/design-patterns/creational/registry/internal/storage"
)

type store struct {
	mu sync.Mutex
	m  map[string]string
}

func init() {
	storage.Register("memory", func(string) (storage.Store, error) {
		return &store{m: map[string]string{}}, nil
	})
}

func (s *store) Put(k, v string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[k] = v
	return nil
}

func (s *store) Get(k string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[k]
	if !ok {
		return "", errors.New("not found: " + k)
	}
	return v, nil
}
