package hashring

import "slices"

// Rendezvous (highest-random-weight) hashing is the main alternative to a
// ring: score every (node, key) pair and pick the highest score. Removing a
// node only moves that node's keys, with no virtual nodes and no sorted
// structure, but each lookup costs O(number of nodes).
type Rendezvous struct {
	nodes []string
}

// Add registers a node (weights are left out to keep the idea bare).
func (h *Rendezvous) Add(node string, _ int) {
	if !slices.Contains(h.nodes, node) {
		h.nodes = append(h.nodes, node)
	}
}

// Remove drops a node.
func (h *Rendezvous) Remove(node string) {
	h.nodes = slices.DeleteFunc(h.nodes, func(n string) bool { return n == node })
}

// Lookup returns the node with the highest score for key.
func (h *Rendezvous) Lookup(key string) string {
	best, bestScore := "", uint32(0)
	for _, n := range h.nodes {
		if s := Hash(n + "|" + key); best == "" || s > bestScore {
			best, bestScore = n, s
		}
	}
	return best
}

// Nodes lists the members.
func (h *Rendezvous) Nodes() []string { return slices.Clone(h.nodes) }
