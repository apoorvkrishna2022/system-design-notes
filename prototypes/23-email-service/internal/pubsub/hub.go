// Package pubsub pushes mailbox events. Every user has a short numbered log. A
// connected client (WebSocket or long poll) asks for "everything after N" and
// sleeps until there is something, so a reconnecting client simply resumes. In
// production this is a fleet of stateful connection servers fed by pub/sub.
package pubsub

import (
	"sync"

	"prototypes/23-email-service/internal/domain"
)

type feed struct {
	events []domain.Event
	seq    int
	bell   chan struct{} // closed (and replaced) to wake every waiter at once
}

type Hub struct {
	mu    sync.Mutex
	feeds map[string]*feed
}

func NewHub() *Hub { return &Hub{feeds: map[string]*feed{}} }

func (h *Hub) feed(user string) *feed {
	f := h.feeds[user]
	if f == nil {
		f = &feed{bell: make(chan struct{})}
		h.feeds[user] = f
	}
	return f
}

func (h *Hub) Publish(user string, e domain.Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	f := h.feed(user)
	f.seq++
	e.Seq = f.seq
	f.events = append(f.events, e)
	if len(f.events) > 100 { // older history comes from the HTTP API
		f.events = f.events[1:]
	}
	close(f.bell)
	f.bell = make(chan struct{})
}

// Since returns events after seq, plus a channel that closes when more arrive.
func (h *Hub) Since(user string, seq int) ([]domain.Event, <-chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	f := h.feed(user)
	var out []domain.Event
	for _, e := range f.events {
		if e.Seq > seq {
			out = append(out, e)
		}
	}
	return out, f.bell
}
