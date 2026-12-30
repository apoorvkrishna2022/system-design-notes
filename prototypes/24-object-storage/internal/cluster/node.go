// Package cluster simulates the data-node machines: a name, a rack, an on/off
// switch in front of the node's storage engine. It stands for the network.
package cluster

import (
	"fmt"
	"sync/atomic"

	"prototypes/24-object-storage/internal/domain"
	"prototypes/24-object-storage/internal/repository"
)

type Node struct {
	ID, Rack string
	store    repository.BlobRepository
	down     atomic.Bool
}

func (n *Node) Name() string     { return n.ID }
func (n *Node) Domain() string   { return n.Rack }
func (n *Node) Alive() bool      { return !n.down.Load() }
func (n *Node) SetAlive(up bool) { n.down.Store(!up) }

// New builds racks x perRack nodes, each with its own storage engine.
func New(racks, perRack int, open func(nodeID string) (repository.BlobRepository, error)) ([]*Node, error) {
	var out []*Node
	for r := 0; r < racks; r++ {
		for i := 0; i < perRack; i++ {
			id := fmt.Sprintf("node-%d%c", r, 'a'+i)
			store, err := open(id)
			if err != nil {
				return nil, err
			}
			out = append(out, &Node{ID: id, Rack: fmt.Sprintf("rack-%d", r), store: store})
		}
	}
	return out, nil
}

func (n *Node) Put(id string, data []byte) error {
	if !n.Alive() {
		return domain.ErrNodeDown
	}
	return n.store.Put(id, data)
}

func (n *Node) Get(id string) ([]byte, error) {
	if !n.Alive() {
		return nil, domain.ErrNodeDown
	}
	return n.store.Get(id)
}

func (n *Node) Delete(id string) {
	if n.Alive() {
		n.store.Delete(id)
	}
}

func (n *Node) Retain(keep map[string]bool) {
	if n.Alive() {
		n.store.Retain(keep)
	}
}

func (n *Node) Compact(minLive float64) (int64, error) {
	if !n.Alive() {
		return 0, nil
	}
	return n.store.Compact(minLive)
}

func (n *Node) Corrupt(id string) error { return n.store.Corrupt(id) }
func (n *Node) Usage() (int64, int)     { return n.store.Usage() }
