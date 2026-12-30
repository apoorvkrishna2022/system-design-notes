package repository

import (
	"maps"
	"slices"
	"sync"

	"prototypes/12-chat-system/internal/domain"
)

// MemorySocial holds rooms; users who share a room count as friends.
type MemorySocial struct {
	mu    sync.RWMutex
	rooms map[string]domain.Room
}

// NewMemorySocial returns an empty store.
func NewMemorySocial() *MemorySocial { return &MemorySocial{rooms: map[string]domain.Room{}} }

func (s *MemorySocial) CreateRoom(r domain.Room) error {
	r.Members = slices.Compact(slices.Sorted(slices.Values(r.Members)))
	if len(r.Members) < 2 || len(r.Members) > domain.MaxGroupMembers {
		return domain.ErrBadRoom
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rooms[r.ID] = r
	return nil
}

func (s *MemorySocial) Room(id string) (domain.Room, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.rooms[id]
	return r, ok
}

func (s *MemorySocial) Friends(user string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	set := map[string]bool{}
	for _, r := range s.rooms {
		if slices.Contains(r.Members, user) {
			for _, m := range r.Members {
				set[m] = m != user
			}
		}
	}
	maps.DeleteFunc(set, func(_ string, friend bool) bool { return !friend })
	return slices.Sorted(maps.Keys(set))
}

// MemoryCursors stores device cursors.
type MemoryCursors struct {
	mu sync.Mutex
	m  map[[2]string]uint64
}

// NewMemoryCursors returns an empty store.
func NewMemoryCursors() *MemoryCursors { return &MemoryCursors{m: map[[2]string]uint64{}} }

// Save only ever moves a cursor forward: a late, older ack is ignored.
func (c *MemoryCursors) Save(user, device string, seq uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k := [2]string{user, device}
	c.m[k] = max(c.m[k], seq)
}

func (c *MemoryCursors) Load(user, device string) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[[2]string{user, device}]
}
