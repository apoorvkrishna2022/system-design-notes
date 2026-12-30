package main

import (
	"maps"
	"slices"
)

// Triple is one edge of the knowledge graph, with the document it came from.
type Triple struct {
	Subject  string `json:"subject"`
	Relation string `json:"relation"`
	Object   string `json:"object"`
	Source   string `json:"-"`
}

func (t Triple) String() string {
	return "[" + t.Source + "] " + t.Subject + " " + t.Relation + " " + t.Object
}

// GraphRepository stores entities and relations. In production: a graph database.
type GraphRepository interface {
	Add(t Triple)
	Entities() []string
	EdgesOf(entity string) []Triple // edges in either direction
}

type memoryGraph struct{ edges map[string][]Triple }

func newMemoryGraph() *memoryGraph { return &memoryGraph{map[string][]Triple{}} }

func (g *memoryGraph) Add(t Triple) {
	g.edges[t.Subject] = append(g.edges[t.Subject], t)
	if t.Object != t.Subject {
		g.edges[t.Object] = append(g.edges[t.Object], t)
	}
}

func (g *memoryGraph) Entities() []string { return slices.Sorted(maps.Keys(g.edges)) }

func (g *memoryGraph) EdgesOf(e string) []Triple { return g.edges[e] }
