// Package repository holds the product catalogue (the environment's data) and
// the search tree.
package repository

import (
	"errors"
	"slices"
	"strings"

	"prototypes/agent-patterns/reasoning/lats/internal/domain"
)

// Catalogue is the environment's data source.
type Catalogue interface {
	Search(word string) []domain.Item
	Get(id string) (domain.Item, error)
}

// Items is an in-memory Catalogue.
type Items []domain.Item

// Search matches the word against item names only.
func (c Items) Search(word string) []domain.Item {
	var out []domain.Item
	for _, i := range c {
		if strings.Contains(i.Name, word) {
			out = append(out, i)
		}
	}
	return out
}

// Get finds an item by ID.
func (c Items) Get(id string) (domain.Item, error) {
	for _, i := range c {
		if i.ID == id {
			return i, nil
		}
	}
	return domain.Item{}, errors.New("no such item")
}

// Default is the demo catalogue. The cheap blue mug is listed as a "cup".
func Default() Items {
	return Items{
		{ID: "m1", Name: "stoneware mug", Kind: "mug", Colour: "blue", Price: 19},
		{ID: "m2", Name: "travel mug", Kind: "mug", Colour: "red", Price: 9},
		{ID: "c7", Name: "enamel cup", Kind: "mug", Colour: "blue", Price: 12},
	}
}

// Tree stores search nodes.
type Tree interface {
	Add(domain.Node) domain.Node
	Get(id int) domain.Node
	Children(id int) []domain.Node
	Update(domain.Node)
}

// MemoryTree stores node ID i at index i-1.
type MemoryTree struct{ nodes []domain.Node }

// NewTree returns an empty tree.
func NewTree() *MemoryTree { return &MemoryTree{} }

// Add appends a node and assigns its ID.
func (t *MemoryTree) Add(n domain.Node) domain.Node {
	n.ID = len(t.nodes) + 1
	n.Actions = slices.Clone(n.Actions)
	t.nodes = append(t.nodes, n)
	return n
}

// Get returns a copy of a node; the zero Node if unknown.
func (t *MemoryTree) Get(id int) domain.Node {
	if id < 1 || id > len(t.nodes) {
		return domain.Node{}
	}
	return t.nodes[id-1]
}

// Children lists child nodes in creation order.
func (t *MemoryTree) Children(id int) []domain.Node {
	var out []domain.Node
	for _, n := range t.nodes {
		if n.Parent == id {
			out = append(out, n)
		}
	}
	return out
}

// Update overwrites a node.
func (t *MemoryTree) Update(n domain.Node) {
	if n.ID >= 1 && n.ID <= len(t.nodes) {
		t.nodes[n.ID-1] = n
	}
}
