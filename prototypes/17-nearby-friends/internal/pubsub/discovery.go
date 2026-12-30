package pubsub

import (
	"prototypes/17-nearby-friends/internal/hashring"
	"slices"
	"sync"
	"time"
)

// Discovery stands for etcd/ZooKeeper. Pub/sub nodes renew a lease by
// heartbeating; a node whose lease expires leaves the ring, and every watcher
// is told so it can move its subscriptions.
type Discovery struct {
	mu       sync.Mutex
	now      func() time.Time
	lease    time.Duration
	nodes    map[string]*Node
	lastSeen map[string]time.Time
	ring     *hashring.Ring
	members  []string
	boots    int // sum of node restart counters
	watchers []func()
}

func NewDiscovery(now func() time.Time, lease time.Duration, names ...string) *Discovery {
	d := &Discovery{now: now, lease: lease, nodes: map[string]*Node{}, lastSeen: map[string]time.Time{}}
	for _, n := range names {
		d.nodes[n] = NewNode(n)
		d.lastSeen[n] = now()
	}
	d.ring, d.members = hashring.New(names), slices.Sorted(slices.Values(names))
	return d
}

// Node returns the node that owns a channel according to the current ring.
func (d *Discovery) Node(channel string) *Node {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.nodes[d.ring.Owner(channel)]
}

func (d *Discovery) Get(name string) *Node {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.nodes[name]
}

func (d *Discovery) Names() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []string
	for n := range d.nodes {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

func (d *Discovery) Watch(fn func()) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.watchers = append(d.watchers, fn)
}

// Heartbeat collects a heartbeat from every node that is up, expires stale
// leases, and if membership changed rebuilds the ring and notifies watchers.
// In production nodes push heartbeats and a timer does the expiry.
func (d *Discovery) Heartbeat() (changed bool) {
	d.mu.Lock()
	var alive []string
	boots := 0
	for name, n := range d.nodes {
		if _, _, _, _, up := n.Stats(); up {
			d.lastSeen[name] = d.now()
		}
		if d.now().Sub(d.lastSeen[name]) < d.lease {
			alive = append(alive, name)
		}
		boots += n.Boot()
	}
	slices.Sort(alive)
	changed = !slices.Equal(alive, d.members) || boots != d.boots
	d.boots = boots
	if changed {
		d.members, d.ring = alive, hashring.New(alive)
	}
	watchers := slices.Clone(d.watchers)
	d.mu.Unlock()
	if changed {
		for _, w := range watchers {
			w()
		}
	}
	return changed
}
