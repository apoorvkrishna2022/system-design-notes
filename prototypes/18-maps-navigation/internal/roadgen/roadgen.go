// Package roadgen generates a synthetic road network (the output the chapter's
// offline pipeline would produce from raw map data).
package roadgen

import (
	"math/rand/v2"

	"prototypes/18-maps-navigation/internal/domain"
)

const (
	Side      = 257    // intersections per side (~200 m apart, ~51 km square)
	Step      = 0.0018 // degrees between intersections
	TileNodes = 16     // intersections per routing tile side
	TilesSide = (Side + TileNodes - 1) / TileNodes
	OriginLat = 12.80
	OriginLon = 77.40
)

// Network is the adjacency list of every intersection.
type Network struct {
	Pos   map[domain.NodeID]domain.Point
	Edges map[domain.NodeID][]domain.Edge
	grid  [Side][Side]domain.NodeID
}

// At returns the node at grid row r, column c.
func (n *Network) At(r, c int) domain.Place {
	id := n.grid[r][c]
	return domain.Place{ID: id, Pos: n.Pos[id]}
}

func classOf(line int) domain.Class {
	switch {
	case line%32 == 0:
		return domain.Highway
	case line%8 == 0:
		return domain.Arterial
	}
	return domain.Local
}

// Generate builds the network deterministically: a jittered grid where every
// 8th line is arterial, every 32nd a highway, and 8% of local streets are
// missing so routes are not trivial.
func Generate(seed uint64) *Network {
	r := rand.New(rand.NewPCG(seed, seed+1))
	n := &Network{Pos: map[domain.NodeID]domain.Point{}, Edges: map[domain.NodeID][]domain.Edge{}}
	next := make([]int, TilesSide*TilesSide)
	for row := range Side {
		for col := range Side {
			t := row/TileNodes*TilesSide + col/TileNodes
			id := domain.NodeID(t<<16 | next[t])
			next[t]++
			n.grid[row][col] = id
			n.Pos[id] = domain.Point{
				Lat: OriginLat + (float64(row)+0.5*(r.Float64()-0.5))*Step,
				Lon: OriginLon + (float64(col)+0.5*(r.Float64()-0.5))*Step,
			}
		}
	}
	link := func(a, b domain.NodeID, c domain.Class) {
		if c == domain.Local && r.Float64() < 0.08 {
			return
		}
		d := domain.Distance(n.Pos[a], n.Pos[b])
		n.Edges[a] = append(n.Edges[a], domain.Edge{To: b, Pos: n.Pos[b], Meters: d, Class: c})
		n.Edges[b] = append(n.Edges[b], domain.Edge{To: a, Pos: n.Pos[a], Meters: d, Class: c})
	}
	for row := range Side {
		for col := range Side {
			if col+1 < Side {
				link(n.grid[row][col], n.grid[row][col+1], classOf(row))
			}
			if row+1 < Side {
				link(n.grid[row][col], n.grid[row+1][col], classOf(col))
			}
		}
	}
	return n
}
