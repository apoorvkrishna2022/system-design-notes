package repository

import (
	"maps"
	"sync"

	"prototypes/08-url-shortener/internal/domain"
)

type linkAggregate struct {
	domain.LinkStats
	visitors map[string]bool // exact set; at scale use HyperLogLog
}

// MemoryStats implements StatsRepository.
type MemoryStats struct {
	mu    sync.Mutex
	links map[string]*linkAggregate
}

func NewMemoryStats() *MemoryStats { return &MemoryStats{links: map[string]*linkAggregate{}} }

func (m *MemoryStats) Apply(c domain.Click) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.links[c.Code]
	if s == nil {
		s = &linkAggregate{
			LinkStats: domain.LinkStats{Referrers: map[string]int{}, PerMinute: map[string]int{}},
			visitors:  map[string]bool{},
		}
		m.links[c.Code] = s
	}
	s.Clicks++
	if c.Referrer == "" {
		c.Referrer = "direct"
	}
	s.Referrers[c.Referrer]++
	s.PerMinute[c.At.UTC().Format("2006-01-02T15:04Z")]++
	s.visitors[c.IP] = true
	s.UniqueVisitors = len(s.visitors)
}

// Get returns a copy that stays safe to read while writes continue.
func (m *MemoryStats) Get(code string) domain.LinkStats {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := domain.LinkStats{Referrers: map[string]int{}, PerMinute: map[string]int{}}
	if s := m.links[code]; s != nil {
		out.Clicks, out.UniqueVisitors = s.Clicks, s.UniqueVisitors
		maps.Copy(out.Referrers, s.Referrers)
		maps.Copy(out.PerMinute, s.PerMinute)
	}
	return out
}
