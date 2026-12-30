// Package repository remembers solved subproblems, so later questions can reuse
// them. In production this is a cache keyed by the normalised subquestion.
package repository

// Solution is one solved subproblem.
type Solution struct{ Problem, Answer string }

// Solutions is what the service needs.
type Solutions interface {
	Get(problem string) (string, bool)
	Put(problem, answer string)
	All() []Solution // in the order solved
}

// Memory keeps them in order. Not safe for concurrent use: the chain is serial.
type Memory struct {
	items []Solution
	index map[string]int
}

// NewMemory returns an empty store.
func NewMemory() *Memory { return &Memory{index: map[string]int{}} }

// Get returns a stored answer.
func (m *Memory) Get(p string) (string, bool) {
	i, ok := m.index[p]
	if !ok {
		return "", false
	}
	return m.items[i].Answer, true
}

// Put stores or replaces an answer.
func (m *Memory) Put(p, a string) {
	if i, ok := m.index[p]; ok {
		m.items[i].Answer = a
		return
	}
	m.index[p] = len(m.items)
	m.items = append(m.items, Solution{p, a})
}

// All returns a copy.
func (m *Memory) All() []Solution { return append([]Solution(nil), m.items...) }
