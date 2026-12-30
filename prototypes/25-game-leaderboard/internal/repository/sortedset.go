package repository

import (
	"math"
	"sync"

	"prototypes/25-game-leaderboard/internal/domain"
	"prototypes/25-game-leaderboard/internal/skiplist"
)

// SortedSet is Redis's ZSET: a hash map (user -> key) for O(1) score lookup
// plus a skip list kept in ranking order. Both are updated together under one
// lock, which plays the role of Redis executing one command at a time.
type SortedSet struct {
	mu   sync.RWMutex
	keys map[string]skiplist.Key
	list *skiplist.List
}

func NewSortedSet() *SortedSet {
	return &SortedSet{keys: map[string]skiplist.Key{}, list: skiplist.New()}
}

func (s *SortedSet) put(k skiplist.Key) {
	if old, ok := s.keys[k.User]; ok {
		s.list.Delete(old)
	}
	s.keys[k.User] = k
	s.list.Insert(k)
}

func (s *SortedSet) Set(user string, score, seq int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.put(skiplist.Key{Score: score, Seq: seq, User: user})
}

func (s *SortedSet) IncrBy(user string, points, seq int64) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	score := s.keys[user].Score + points
	s.put(skiplist.Key{Score: score, Seq: seq, User: user})
	return score
}

// Remove drops a player (used when one moves to another shard).
func (s *SortedSet) Remove(user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if k, ok := s.keys[user]; ok {
		s.list.Delete(k)
		delete(s.keys, user)
	}
}

// Key returns the ranking key of a player.
func (s *SortedSet) Key(user string) (skiplist.Key, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	k, ok := s.keys[user]
	return k, ok
}

func (s *SortedSet) Score(user string) (int64, bool) {
	k, ok := s.Key(user)
	return k.Score, ok
}

// CountBefore is how many players rank ahead of key k.
func (s *SortedSet) CountBefore(k skiplist.Key) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, _ := s.list.CountBefore(k)
	return n
}

// Hops reports the nodes visited to find a player's position.
func (s *SortedSet) Hops(user string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, h := s.list.CountBefore(s.keys[user])
	return h
}

// CountAbove counts scores strictly greater: the position just before the
// first key with this score.
func (s *SortedSet) CountAbove(score int64) int {
	return s.CountBefore(skiplist.Key{Score: score, Seq: math.MinInt64})
}

func (s *SortedSet) Rank(user string) (domain.Entry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	k, ok := s.keys[user]
	if !ok {
		return domain.Entry{}, false
	}
	before, _ := s.list.CountBefore(k)
	above, _ := s.list.CountBefore(skiplist.Key{Score: k.Score, Seq: math.MinInt64})
	return domain.Entry{User: user, Score: k.Score, Rank: above + 1, Position: before + 1}, true
}

func (s *SortedSet) keysAt(from, n int) []skiplist.Key {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.list.Range(from, n)
}

func entries(keys []skiplist.Key) []domain.Entry {
	out := make([]domain.Entry, len(keys))
	for i, k := range keys {
		out[i] = domain.Entry{User: k.User, Score: k.Score}
	}
	return out
}

// Range reads the page and its ranks under one lock, so they describe the same
// moment.
func (s *SortedSet) Range(from, n int) []domain.Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	from = max(from, 1)
	return withRanks(entries(s.list.Range(from, n)), from, func(score int64) int {
		above, _ := s.list.CountBefore(skiplist.Key{Score: score, Seq: math.MinInt64})
		return above
	})
}

func (s *SortedSet) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.list.Len()
}
