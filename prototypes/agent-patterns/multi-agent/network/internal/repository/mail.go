// Package repository is the message bus and each peer's private memory.
package repository

import (
	"slices"
	"strings"
	"sync"

	"prototypes/agent-patterns/multi-agent/network/internal/domain"
)

// Mailbox is a FIFO queue that refuses repeats. Production: a message broker.
type Mailbox interface {
	Send(domain.Message) bool // false: the same thing was already said
	Next() (domain.Message, bool)
}

// Memory keeps what one peer has heard and said. No peer sees another's.
type Memory interface {
	Add(peer, line string)
	Recall(peer string) []string
}

type mailbox struct {
	mu    sync.Mutex
	queue []domain.Message
	seen  map[string]bool
}

// NewMailbox returns an empty mailbox.
func NewMailbox() Mailbox { return &mailbox{seen: map[string]bool{}} }

func (b *mailbox) Send(m domain.Message) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	// Case and spacing are ignored so trivial variations do not slip through.
	key := m.From + "\x00" + m.To + "\x00" + strings.Join(strings.Fields(strings.ToLower(m.Text)), " ")
	if b.seen[key] {
		return false
	}
	b.seen[key] = true
	b.queue = append(b.queue, m)
	return true
}

func (b *mailbox) Next() (domain.Message, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.queue) == 0 {
		return domain.Message{}, false
	}
	m := b.queue[0]
	b.queue = b.queue[1:]
	return m, true
}

type memory struct {
	mu sync.Mutex
	m  map[string][]string
}

// NewMemory returns empty memories.
func NewMemory() Memory { return &memory{m: map[string][]string{}} }

func (r *memory) Add(peer, line string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[peer] = append(r.m[peer], line)
}

func (r *memory) Recall(peer string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.m[peer])
}
