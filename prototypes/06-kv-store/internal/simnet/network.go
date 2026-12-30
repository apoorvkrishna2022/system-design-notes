// Package simnet is the network between nodes, kept in-process (in production:
// RPC over TCP) so that crashes, partitions and slow servers can be produced on
// purpose and reproducibly. Latency is computed, never slept.
package simnet

import "math/rand/v2"

// Network tracks which messages can get through and how long they take.
type Network struct {
	down map[string]bool
	side map[string]int // nodes on different sides cannot talk
	base map[string]int // milliseconds
	rng  *rand.Rand
}

// New creates a healthy network with a seeded random source.
func New(seed uint64) *Network {
	return &Network{down: map[string]bool{}, side: map[string]int{}, base: map[string]int{},
		rng: rand.New(rand.NewPCG(seed, seed))}
}

// SetDown marks a process as dead or alive.
func (n *Network) SetDown(id string, down bool) { n.down[id] = down }

// Partition separates group from everybody else. No arguments heals.
func (n *Network) Partition(group ...string) {
	n.side = map[string]int{}
	for _, id := range group {
		n.side[id] = 1
	}
}

// Reachable reports whether a message can get from a to b.
func (n *Network) Reachable(a, b string) bool {
	return !n.down[a] && !n.down[b] && n.side[a] == n.side[b]
}

// SetLatency sets a node's typical response time.
func (n *Network) SetLatency(id string, ms int) { n.base[id] = ms }

// Latency samples one response time: the base plus up to 40 ms of jitter.
func (n *Network) Latency(id string) int { return n.base[id] + n.rng.IntN(40) }

// Perm returns a random ordering of 0..count-1, used to pick gossip peers.
func (n *Network) Perm(count int) []int { return n.rng.Perm(count) }
