// Package repository holds three memory stores behind one interface. In
// production these would be a vector index or a database; the difference that
// matters here is what a write does to what was already there.
package repository

import "prototypes/agent-patterns/evals/memory-recall-update/internal/domain"

// Memory is an agent's long-term memory.
type Memory interface {
	Name() string
	Apply(op domain.Op)
	// Current returns the value the store would retrieve for k.
	Current(k domain.Key) (string, bool)
	// Previous returns the value before the current one.
	Previous(k domain.Key) (string, bool)
}

// AppendOnly never changes anything it has saved. All records about a key look
// equally relevant to a similarity search; this one breaks the tie by returning
// the oldest, so stale facts keep winning and "forget" does nothing.
type AppendOnly struct{ log []domain.Op }

func (*AppendOnly) Name() string { return "append-only" }

// Apply implements Memory.
func (m *AppendOnly) Apply(op domain.Op) {
	if !op.Forget {
		m.log = append(m.log, op)
	}
}

// Current implements Memory.
func (m *AppendOnly) Current(k domain.Key) (string, bool) {
	for _, op := range m.log {
		if op.Key == k {
			return op.Value, true
		}
	}
	return "", false
}

// Previous has no notion of time, so it can only give the same first match.
func (m *AppendOnly) Previous(k domain.Key) (string, bool) { return m.Current(k) }

// Overwrite keeps only the newest value and destroys the old one.
type Overwrite struct{ now map[domain.Key]string }

// NewOverwrite returns an empty store.
func NewOverwrite() *Overwrite { return &Overwrite{now: map[domain.Key]string{}} }

// Name implements Memory.
func (*Overwrite) Name() string { return "overwrite" }

// Apply implements Memory.
func (m *Overwrite) Apply(op domain.Op) {
	if op.Forget {
		delete(m.now, op.Key)
		return
	}
	m.now[op.Key] = op.Value
}

// Current implements Memory.
func (m *Overwrite) Current(k domain.Key) (string, bool) {
	v, ok := m.now[k]
	return v, ok
}

// Previous implements Memory: history is gone.
func (*Overwrite) Previous(domain.Key) (string, bool) { return "", false }

// Versioned supersedes: the newest value is current, older ones are kept as
// history, and forget erases the whole history.
type Versioned struct{ history map[domain.Key][]string }

// NewVersioned returns an empty store.
func NewVersioned() *Versioned { return &Versioned{history: map[domain.Key][]string{}} }

// Name implements Memory.
func (*Versioned) Name() string { return "versioned" }

// Apply implements Memory.
func (m *Versioned) Apply(op domain.Op) {
	if op.Forget {
		delete(m.history, op.Key)
		return
	}
	h := m.history[op.Key]
	if len(h) > 0 && h[len(h)-1] == op.Value {
		return // repeating a fact is not a change
	}
	m.history[op.Key] = append(h, op.Value)
}

func (m *Versioned) at(k domain.Key, back int) (string, bool) {
	h := m.history[k]
	if len(h) <= back {
		return "", false
	}
	return h[len(h)-1-back], true
}

// Current implements Memory.
func (m *Versioned) Current(k domain.Key) (string, bool) { return m.at(k, 0) }

// Previous implements Memory.
func (m *Versioned) Previous(k domain.Key) (string, bool) { return m.at(k, 1) }
