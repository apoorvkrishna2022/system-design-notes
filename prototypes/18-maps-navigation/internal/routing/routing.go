// Package routing has the shortest-path algorithms. They see the road network
// only through Graph, so they work on an in-memory graph or on tiles fetched on
// demand.
package routing

import (
	"math"

	"prototypes/18-maps-navigation/internal/domain"
	"prototypes/18-maps-navigation/internal/pqueue"
)

// Graph yields the outgoing edges of a node whose class is at least minClass.
type Graph interface {
	Expand(id domain.NodeID, minClass domain.Class) ([]domain.Edge, error)
}

// Cost is the travel time in seconds of an edge under current traffic.
type Cost func(from, to domain.NodeID, e domain.Edge) float64

type label struct {
	g      float64 // best known time from the start
	meters float64 // length of the edge used to get here
	prev   domain.NodeID
	pos    domain.Point
	done   bool
}

type item struct {
	f  float64
	id domain.NodeID
}

// search is one direction of a shortest-path run.
type search struct {
	labels map[domain.NodeID]*label
	open   *pqueue.Heap[item]
	start  domain.Place
}

func newSearch(start domain.Place, h float64) *search {
	s := &search{labels: map[domain.NodeID]*label{start.ID: {pos: start.Pos, prev: start.ID}},
		open: pqueue.New(func(a, b item) bool { return a.f < b.f }), start: start}
	s.open.Push(item{h, start.ID})
	return s
}

// next pops the cheapest unfinished node. Stale heap entries (a node pushed
// again with a better cost) are skipped instead of being updated in place.
func (s *search) next() (domain.NodeID, *label, bool) {
	for s.open.Len() > 0 {
		id := s.open.Pop().id
		if l := s.labels[id]; !l.done {
			l.done = true
			return id, l, true
		}
	}
	return 0, nil, false
}

// relax records a cheaper way to reach e.To.
func (s *search) relax(from domain.NodeID, e domain.Edge, g, h float64) bool {
	l := s.labels[e.To]
	if l == nil {
		l = &label{g: math.Inf(1), pos: e.Pos}
		s.labels[e.To] = l
	}
	if l.done || g >= l.g {
		return false
	}
	l.g, l.prev, l.meters = g, from, e.Meters
	s.open.Push(item{g + h, e.To})
	return true
}

// walk follows prev pointers from id back to the start.
func (s *search) walk(id domain.NodeID) (path []domain.Place, meters float64) {
	for {
		l := s.labels[id]
		path = append(path, domain.Place{ID: id, Pos: l.pos})
		if id == s.start.ID {
			return path, meters
		}
		meters += l.meters
		id = l.prev
	}
}

func reverse(p []domain.Place) {
	for i, j := 0, len(p)-1; i < j; i, j = i+1, j-1 {
		p[i], p[j] = p[j], p[i]
	}
}

// bestFirst is Dijkstra when h is zero and A* otherwise.
func bestFirst(g Graph, from, to domain.Place, cost Cost, h func(domain.Point) float64) (domain.Route, error) {
	s := newSearch(from, h(from.Pos))
	settled := 0
	for {
		id, l, ok := s.next()
		if !ok {
			return domain.Route{Settled: settled}, domain.ErrNoRoute
		}
		settled++
		if id == to.ID {
			path, m := s.walk(id)
			reverse(path)
			return domain.Route{Path: path, Meters: m, Seconds: l.g, Settled: settled}, nil
		}
		edges, err := g.Expand(id, domain.Local)
		if err != nil {
			return domain.Route{}, err
		}
		for _, e := range edges {
			s.relax(id, e, l.g+cost(id, e.To, e), h(e.Pos))
		}
	}
}

// Dijkstra explores in order of time from the start: a growing circle.
func Dijkstra(g Graph, from, to domain.Place, cost Cost) (domain.Route, error) {
	return bestFirst(g, from, to, cost, func(domain.Point) float64 { return 0 })
}

// AStar adds a lower bound of the remaining time (straight line at the fastest
// speed). Because it never over-estimates, the answer stays optimal while the
// search leans towards the destination.
func AStar(g Graph, from, to domain.Place, cost Cost) (domain.Route, error) {
	return bestFirst(g, from, to, cost, func(p domain.Point) float64 {
		return domain.Distance(p, to.Pos) / domain.MaxSpeed
	})
}

// Radii says how far (metres) from an end of the trip the smaller road classes
// are still considered. Smaller radii mean less work and worse routes.
type Radii struct{ Local, Arterial float64 }

// DefaultRadii are generous enough to reach the next bigger road.
var DefaultRadii = Radii{Local: 2000, Arterial: 8000}

func (r Radii) minClass(distFromEnd float64) domain.Class {
	switch {
	case distFromEnd <= r.Local:
		return domain.Local
	case distFromEnd <= r.Arterial:
		return domain.Arterial
	}
	return domain.Highway
}

// Hierarchical searches from both ends at once and, far from an end, looks only
// at bigger roads (and therefore only loads the coarser routing tiles). It
// mimics how people drive: side street, main road, highway, and back. It is
// much cheaper but NOT guaranteed optimal.
func Hierarchical(g Graph, from, to domain.Place, cost Cost) (domain.Route, error) {
	return HierarchicalWith(g, from, to, cost, DefaultRadii)
}

// HierarchicalWith is Hierarchical with chosen pruning radii.
func HierarchicalWith(g Graph, from, to domain.Place, cost Cost, radii Radii) (domain.Route, error) {
	if from.ID == to.ID {
		return domain.Route{Path: []domain.Place{from}}, nil
	}
	sides := [2]*search{newSearch(from, 0), newSearch(to, 0)}
	best, meet, settled := math.Inf(1), domain.NodeID(0), 0
	for sides[0].open.Len() > 0 && sides[1].open.Len() > 0 {
		// Any undiscovered path costs at least both frontiers combined.
		if sides[0].open.Peek().f+sides[1].open.Peek().f >= best {
			break
		}
		d := 0
		if sides[1].open.Peek().f < sides[0].open.Peek().f {
			d = 1
		}
		s, other := sides[d], sides[1-d]
		id, l, ok := s.next()
		if !ok {
			break
		}
		settled++
		edges, err := g.Expand(id, radii.minClass(domain.Distance(l.pos, s.start.Pos)))
		if err != nil {
			return domain.Route{}, err
		}
		for _, e := range edges {
			var t float64
			if d == 0 {
				t = cost(id, e.To, e)
			} else {
				t = cost(e.To, id, e) // backwards search drives e.To -> id
			}
			s.relax(id, e, l.g+t, 0)
			if o := other.labels[e.To]; o != nil {
				if total := s.labels[e.To].g + o.g; total < best {
					best, meet = total, e.To
				}
			}
		}
	}
	if math.IsInf(best, 1) {
		return AStar(g, from, to, cost) // pruning cut every path: search fully
	}
	head, m1 := sides[0].walk(meet)
	tail, m2 := sides[1].walk(meet)
	reverse(head)
	return domain.Route{Path: append(head, tail[1:]...), Meters: m1 + m2, Seconds: best, Settled: settled}, nil
}
