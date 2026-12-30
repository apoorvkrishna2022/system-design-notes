package main

import "sync"

// Counter counts requests per API key.
type Counter interface {
	Inc(key string, work func())
	Get(key string) int
}

type stripe struct {
	mu sync.Mutex
	m  map[string]int
}

// Striped splits one map into independent shards, each with its own lock, so
// requests for different keys rarely wait for each other.
type Striped struct{ stripes []stripe }

// NewStriped(1) is the ordinary single-lock map.
func NewStriped(n int) *Striped {
	s := &Striped{stripes: make([]stripe, max(n, 1))}
	for i := range s.stripes {
		s.stripes[i].m = map[string]int{}
	}
	return s
}

// fnv1a is a tiny non-cryptographic hash: the same key must always pick the
// same stripe, and keys should spread evenly.
func fnv1a(s string) uint32 {
	h := uint32(2166136261)
	for i := range len(s) {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

func (s *Striped) stripe(key string) *stripe {
	return &s.stripes[fnv1a(key)%uint32(len(s.stripes))]
}

// Inc runs work (stands for per-key bookkeeping) under the key's lock.
func (s *Striped) Inc(key string, work func()) {
	st := s.stripe(key)
	st.mu.Lock()
	defer st.mu.Unlock()
	if work != nil {
		work()
	}
	st.m[key]++
}

func (s *Striped) Get(key string) int {
	st := s.stripe(key)
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.m[key]
}
