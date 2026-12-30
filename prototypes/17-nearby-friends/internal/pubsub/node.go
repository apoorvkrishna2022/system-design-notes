// Package pubsub is an in-process message bus plus the service discovery that
// spreads its channels over several nodes.
package pubsub

import (
	"prototypes/17-nearby-friends/internal/domain"
	"prototypes/17-nearby-friends/internal/queue"
	"sync"
)

// Node stands for one Redis pub/sub server: it keeps only the list of
// subscribers per channel, never the messages. Delivery is at most once: with
// no subscriber, or with the node down, a message simply disappears.
type Node struct {
	Name string
	mu   sync.Mutex
	up   bool
	boot int // incremented on every restart, so clients notice lost state
	subs map[string]map[*queue.Queue[domain.Message]]bool
	// counters for the demo
	Published, Delivered, Lost int
}

func NewNode(name string) *Node {
	return &Node{Name: name, up: true, subs: map[string]map[*queue.Queue[domain.Message]]bool{}}
}

func (n *Node) Subscribe(ch string, q *queue.Queue[domain.Message]) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.up {
		return
	}
	if n.subs[ch] == nil {
		n.subs[ch] = map[*queue.Queue[domain.Message]]bool{}
	}
	n.subs[ch][q] = true
}

func (n *Node) Unsubscribe(ch string, q *queue.Queue[domain.Message]) {
	n.mu.Lock()
	defer n.mu.Unlock()
	delete(n.subs[ch], q)
	if len(n.subs[ch]) == 0 {
		delete(n.subs, ch) // an unused channel costs nothing
	}
}

func (n *Node) Publish(m domain.Message) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.up {
		n.Lost++
		return
	}
	n.Published++
	for q := range n.subs[m.Channel] {
		n.Delivered++
		q.Push(m)
	}
}

// SetUp crashes (false) or restarts (true) the node. A crash forgets every
// subscription, exactly like restarting a real in-memory server.
func (n *Node) SetUp(up bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if up && !n.up {
		n.boot++
	}
	n.up = up
	if !up {
		n.subs = map[string]map[*queue.Queue[domain.Message]]bool{}
	}
}

// Boot returns the restart counter.
func (n *Node) Boot() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.boot
}

func (n *Node) Stats() (channels, published, delivered, lost int, up bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.subs), n.Published, n.Delivered, n.Lost, n.up
}
