// Package repository keeps every scored draft of one refinement run.
// In production this would be a table keyed by (request id, iteration).
package repository

import "sync"

type Draft struct {
	Iteration int
	Text      string
	Scores    map[string]int // nil when the feedback was unusable
	Total     int
	Advice    string
}

type Drafts interface {
	Add(Draft)
	All() []Draft
	Best() (Draft, bool) // highest total; the earliest wins a tie
}

type Memory struct {
	mu     sync.Mutex
	drafts []Draft
}

func (m *Memory) Add(d Draft) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.drafts = append(m.drafts, d)
}

func (m *Memory) All() []Draft {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Draft(nil), m.drafts...)
}

func (m *Memory) Best() (best Draft, ok bool) {
	for _, d := range m.All() {
		if d.Scores != nil && (!ok || d.Total > best.Total) {
			best, ok = d, true
		}
	}
	return best, ok
}
