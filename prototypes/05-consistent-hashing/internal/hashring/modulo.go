package hashring

import "slices"

// Modulo is the naive scheme from the chapter: node = hash(key) % N.
// Lookups are trivially cheap and balanced, but N is part of the formula, so
// changing the number of nodes changes the answer for most keys.
type Modulo struct {
	nodes []string
}

// Add registers a node. Modulo hashing has no notion of weight.
func (m *Modulo) Add(node string, _ int) {
	if !slices.Contains(m.nodes, node) {
		m.nodes = append(m.nodes, node)
	}
}

// Remove drops a node, shifting the index of every node after it.
func (m *Modulo) Remove(node string) {
	m.nodes = slices.DeleteFunc(m.nodes, func(n string) bool { return n == node })
}

// Lookup returns hash(key) % N.
func (m *Modulo) Lookup(key string) string {
	if len(m.nodes) == 0 {
		return ""
	}
	return m.nodes[Hash(key)%uint32(len(m.nodes))]
}

// Nodes lists the members.
func (m *Modulo) Nodes() []string { return slices.Clone(m.nodes) }
