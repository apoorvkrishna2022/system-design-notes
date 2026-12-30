// Package demo wires a small cluster of chat servers and narrates scenarios.
package demo

import (
	"fmt"
	"sync"
	"time"

	"prototypes/12-chat-system/internal/client"
	"prototypes/12-chat-system/internal/discovery"
	"prototypes/12-chat-system/internal/domain"
	"prototypes/12-chat-system/internal/pubsub"
	"prototypes/12-chat-system/internal/repository"
	"prototypes/12-chat-system/internal/sequencer"
	"prototypes/12-chat-system/internal/service"
	"prototypes/12-chat-system/internal/transport"
)

// Timing of the failure detectors. Real systems use seconds (the chapter
// suggests 30s); the demo scales them down.
type Timing struct{ Heartbeat, Timeout, Lease time.Duration }

// PushLog records push notifications that would have been sent.
type PushLog struct {
	mu    sync.Mutex
	lines []string
	Print func(string)
}

// Push implements service.Pusher.
func (p *PushLog) Push(user string, m domain.Message) {
	line := fmt.Sprintf("push to %s: new message from %s", user, m.From)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lines = append(p.lines, line)
	if p.Print != nil {
		p.Print(line)
	}
}

// Lines returns what was pushed.
func (p *PushLog) Lines() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.lines...)
}

// Cluster is several chat servers sharing the backend.
type Cluster struct {
	Chat     *service.Chat
	Presence *service.Presence
	Registry *discovery.Registry
	Inbox    *repository.MemoryInbox
	Pushes   *PushLog
	Tokens   transport.Tokens
	Servers  []*transport.ChatServer
	Timing   Timing
	stop     chan struct{}
}

// NewCluster starts n chat servers over the given message store.
func NewCluster(n int, t Timing, messages repository.MessageRepository, key []byte) (*Cluster, error) {
	social := repository.NewMemorySocial()
	for _, r := range []domain.Room{{ID: "ann-bob", Members: []string{"ann", "bob"}}, {ID: "team", Members: []string{"ann", "bob", "cat"}}} {
		if err := social.CreateRoom(r); err != nil {
			return nil, err
		}
	}
	c := &Cluster{Inbox: repository.NewMemoryInbox(), Pushes: &PushLog{}, Timing: t, stop: make(chan struct{}),
		Tokens: transport.Tokens{Key: key}, Registry: discovery.New(t.Lease, time.Now)}
	c.Chat = &service.Chat{Messages: messages, Inbox: c.Inbox, Cursors: repository.NewMemoryCursors(),
		Social: social, Pusher: c.Pushes, Order: &sequencer.Sequencer{}, Bus: pubsub.New[domain.Frame]()}
	c.Presence = service.NewPresence(c.Chat, t.Timeout, time.Now)
	for i := range n {
		s, err := transport.StartChatServer(fmt.Sprintf("chat-%d", i+1), "eu", c.Chat, c.Presence, c.Registry, c.Tokens, t.Lease/4)
		if err != nil {
			c.Close()
			return nil, err
		}
		c.Servers = append(c.Servers, s)
	}
	go func() {
		tick := time.NewTicker(t.Timeout / 4)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				c.Presence.Sweep()
			case <-c.stop:
				return
			}
		}
	}()
	return c, nil
}

// Kill crashes the named server.
func (c *Cluster) Kill(id string) bool {
	for _, s := range c.Servers {
		if s.ID == id {
			s.Kill()
			return true
		}
	}
	return false
}

// Close stops everything.
func (c *Cluster) Close() {
	close(c.stop)
	for _, s := range c.Servers {
		s.Kill()
	}
}

// Connect does what an app does on start: ask discovery, then open the socket.
func (c *Cluster) Connect(d *client.Device, since string) error {
	s, err := c.Registry.Pick("eu")
	if err != nil {
		return err
	}
	return d.Connect("ws://"+s.Addr+"/ws", c.Tokens.Issue(d.User), c.Timing.Heartbeat, since)
}
