// Package service is the distributed part of the store: membership, quorum
// coordination, failure handling and repair. It reaches each node's data only
// through the repository interfaces.
package service

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"prototypes/06-kv-store/internal/domain"
	"prototypes/06-kv-store/internal/gossip"
	"prototypes/06-kv-store/internal/hashring"
	"prototypes/06-kv-store/internal/repository"
	"prototypes/06-kv-store/internal/simnet"
)

// node is one server. Every node has the same responsibilities: no leader.
type node struct {
	id, zone   string
	repo       repository.ReplicaRepository // nil while the process is down
	epoch      int                          // times the node has lost its data
	generation uint64                       // times the process has started
	view       *gossip.Table
}

// actor is the name used in dots. A node that lost its data also lost its write
// counter, so it takes a new name or it would reissue old dots.
func (n *node) actor() string {
	if n.epoch == 0 {
		return n.id
	}
	return fmt.Sprintf("%s.%d", n.id, n.epoch+1)
}

// Cluster simulates all the servers in one process. One mutex serialises every
// operation, which keeps the simulation deterministic.
type Cluster struct {
	mu      sync.Mutex
	quorum  domain.Quorum
	store   repository.Store
	ring    *hashring.Ring
	net     *simnet.Network
	nodes   map[string]*node
	ids     []string
	pending []delivery // replica writes still in flight
	round   int        // gossip rounds so far
}

// delivery is a replica write the coordinator did not wait for.
type delivery struct {
	from, to, hintFor, key string
	versions               []domain.Version
}

// NewCluster creates an empty cluster; add servers with AddNode.
func NewCluster(store repository.Store, q domain.Quorum) *Cluster {
	return &Cluster{quorum: q, store: store, ring: hashring.New(64), net: simnet.New(1), nodes: map[string]*node{}}
}

// AddNode joins a server. It receives data at the next anti-entropy.
func (c *Cluster) AddNode(id, zone string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.nodes[id] != nil || id == "" {
		return fmt.Errorf("cannot add node %q", id)
	}
	repo, err := c.store.Open(id)
	if err != nil {
		return err
	}
	n := &node{id: id, zone: zone, repo: repo, generation: 1, view: gossip.New()}
	c.nodes[id] = n
	c.ids = append(c.ids, id)
	c.ring.Add(id, zone)
	c.net.SetLatency(id, 2)
	// Membership is seeded: everyone learns of the newcomer and vice versa.
	for _, other := range c.ids {
		n.view.Track(other, c.round)
		c.nodes[other].view.Track(id, c.round)
	}
	return nil
}

// Close stops every node and removes their data.
func (c *Cluster) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, n := range c.nodes {
		if n.repo != nil {
			n.repo.Close()
		}
	}
	return c.store.Close()
}

// SetQuorum changes N, W, R and friends at run time.
func (c *Cluster) SetQuorum(q domain.Quorum) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.quorum = q
}

// SetLatency makes a node faster or slower.
func (c *Cluster) SetLatency(id string, ms int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.net.SetLatency(id, ms)
}

func (c *Cluster) node(id string) (*node, error) {
	if n := c.nodes[id]; n != nil {
		return n, nil
	}
	return nil, fmt.Errorf("%w %q", domain.ErrUnknownNode, id)
}

func (c *Cluster) stop(n *node) {
	if n.repo != nil {
		n.repo.Close()
		n.repo = nil
		c.net.SetDown(n.id, true)
	}
}

func (c *Cluster) start(n *node) error {
	repo, err := c.store.Open(n.id)
	if err != nil {
		return err
	}
	n.repo = repo
	n.generation++
	if !c.store.Durable() {
		n.epoch++
	}
	for _, other := range c.ids {
		n.view.Track(other, c.round)
	}
	c.net.SetDown(n.id, false)
	return nil
}

// Kill crashes a node's process.
func (c *Cluster) Kill(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, err := c.node(id)
	if err == nil {
		c.stop(n)
	}
	return err
}

// Revive restarts a crashed node.
func (c *Cluster) Revive(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, err := c.node(id)
	if err != nil || n.repo != nil {
		return err
	}
	return c.start(n)
}

// Wipe is a permanent failure: the disk is replaced and comes back empty.
func (c *Cluster) Wipe(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, err := c.node(id)
	if err != nil {
		return err
	}
	c.stop(n)
	if err := c.store.Destroy(id); err != nil {
		return err
	}
	if c.store.Durable() {
		n.epoch++
	}
	return c.start(n)
}

// Partition separates the listed nodes from the rest. No arguments heals.
func (c *Cluster) Partition(group ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var errs []error
	for _, id := range group {
		_, err := c.node(id)
		errs = append(errs, err)
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	c.net.Partition(group...)
	return nil
}

// Replicas returns the key's home nodes and the fallback order after them.
func (c *Cluster) Replicas(key string) (home, fallback []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ring.Preference(key, c.quorum.N)
}

// Zone is the datacenter of a node.
func (c *Cluster) Zone(id string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n := c.nodes[id]; n != nil {
		return n.zone
	}
	return ""
}

// Peek reads one node's own copy, bypassing the quorum.
func (c *Cluster) Peek(id, key string) ([]domain.Version, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, err := c.node(id)
	if err != nil || n.repo == nil {
		return nil, err
	}
	return n.repo.Load(key)
}

// Status describes every node.
func (c *Cluster) Status() ([]domain.NodeStatus, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []domain.NodeStatus
	for _, id := range slices.Clone(c.ids) {
		n := c.nodes[id]
		s := domain.NodeStatus{ID: id, Zone: n.zone, Up: n.repo != nil, Suspects: []string{}}
		if n.repo != nil {
			data, err := n.repo.All()
			if err != nil {
				return nil, err
			}
			hints, err := n.repo.Hints()
			if err != nil {
				return nil, err
			}
			s.Keys, s.Hints, s.Suspects = len(data), len(hints), c.suspectsOf(n)
		}
		out = append(out, s)
	}
	return out, nil
}
