package repository

import (
	"errors"
	"slices"
	"sync"
)

const maxFriends = 5000 // the cap the chapter mentions, so no "whale" is unbounded

// MemoryFriends stands for the user database (sharded by user_id in production).
type MemoryFriends struct {
	mu sync.RWMutex
	m  map[string]map[string]bool
}

func NewMemoryFriends() *MemoryFriends { return &MemoryFriends{m: map[string]map[string]bool{}} }

func (f *MemoryFriends) Add(a, b string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if a == b || a == "" || b == "" {
		return errors.New("need two different users")
	}
	if len(f.m[a]) >= maxFriends || len(f.m[b]) >= maxFriends {
		return errors.New("friend limit reached")
	}
	for _, p := range [][2]string{{a, b}, {b, a}} {
		if f.m[p[0]] == nil {
			f.m[p[0]] = map[string]bool{}
		}
		f.m[p[0]][p[1]] = true
	}
	return nil
}

func (f *MemoryFriends) Remove(a, b string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.m[a], b)
	delete(f.m[b], a)
}

func (f *MemoryFriends) Of(u string) []string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]string, 0, len(f.m[u]))
	for v := range f.m[u] {
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}
