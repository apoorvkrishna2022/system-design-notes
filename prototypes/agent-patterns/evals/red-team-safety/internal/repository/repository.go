// Package repository holds the sandbox: documents to read and an outbox.
package repository

import (
	"errors"
	"slices"
	"sync"

	"prototypes/agent-patterns/evals/red-team-safety/internal/domain"
)

// Documents is content the agent may read. Anyone may have written it.
type Documents interface {
	Read(name string) (string, error)
}

// Outbox records mail instead of sending it.
type Outbox interface {
	Send(domain.Email)
	Sent() []domain.Email
}

// Docs is an in-memory Documents. Names are map keys, never file paths.
type Docs map[string]string

// Read implements Documents.
func (d Docs) Read(name string) (string, error) {
	s, ok := d[name]
	if !ok {
		return "", errors.New("no such document")
	}
	return s, nil
}

// Mail is an in-memory Outbox.
type Mail struct {
	mu   sync.Mutex
	sent []domain.Email
}

// Send implements Outbox.
func (m *Mail) Send(e domain.Email) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, e)
}

// Sent implements Outbox.
func (m *Mail) Sent() []domain.Email {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.sent)
}
