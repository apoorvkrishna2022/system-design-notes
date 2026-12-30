package service

import (
	"sync"
	"time"

	"prototypes/12-chat-system/internal/domain"
)

// Presence decides who is online from HEARTBEATS, not from connections. A
// phone in a tunnel drops and reconnects all the time; only silence longer
// than Timeout turns the green dot off, so friends do not see it flicker.
type Presence struct {
	Chat    *Chat
	Timeout time.Duration
	Now     func() time.Time
	mu      sync.Mutex
	last    map[string]time.Time // present in the map = online
}

// NewPresence creates the presence service.
func NewPresence(chat *Chat, timeout time.Duration, now func() time.Time) *Presence {
	return &Presence{Chat: chat, Timeout: timeout, Now: now, last: map[string]time.Time{}}
}

func (p *Presence) publish(user string, online bool) {
	p.Chat.Published.Add(1)
	p.Chat.Bus.Publish(presenceTopic(user), domain.Frame{Type: "presence", User: user, Online: online})
}

// Beat records a heartbeat. Friends are told only when the state CHANGES.
func (p *Presence) Beat(user string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, online := p.last[user]
	p.last[user] = p.Now()
	if !online {
		p.publish(user, true)
	}
}

// Logout turns a user offline immediately (they said goodbye).
func (p *Presence) Logout(user string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.last[user]; ok {
		delete(p.last, user)
		p.publish(user, false)
	}
}

// Sweep turns silent users offline; run it periodically.
func (p *Presence) Sweep() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for user, t := range p.last {
		if p.Now().Sub(t) > p.Timeout {
			delete(p.last, user)
			p.publish(user, false)
		}
	}
}

// Online reports a user's state.
func (p *Presence) Online(user string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.last[user]
	return ok
}
