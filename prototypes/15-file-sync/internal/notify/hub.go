// Package notify is the publish/subscribe core of the notification service.
//
// Long polling: the client asks "anything after cursor N?" and the server holds
// the request open until there is, or a timeout passes. Updates arrive almost
// at once without a permanent two-way connection.
package notify

import "sync"

type Hub struct {
	mu      sync.Mutex
	waiters map[string]chan struct{} // closed on the next event for a user
}

func NewHub() *Hub { return &Hub{waiters: map[string]chan struct{}{}} }

// Subscribe returns a channel closed at the next Publish for user. Subscribe
// BEFORE checking for changes; otherwise an event landing between the check and
// the wait is lost.
func (h *Hub) Subscribe(user string) <-chan struct{} {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.waiters[user]
	if !ok {
		ch = make(chan struct{})
		h.waiters[user] = ch
	}
	return ch
}

// Publish wakes every waiter of user at once (closing a channel broadcasts).
func (h *Hub) Publish(user string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch, ok := h.waiters[user]; ok {
		close(ch)
		delete(h.waiters, user)
	}
}
