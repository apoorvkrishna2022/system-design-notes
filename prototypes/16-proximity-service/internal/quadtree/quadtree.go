package quadtree

import (
	"math"
	"prototypes/16-proximity-service/internal/domain"
	"prototypes/16-proximity-service/internal/pqueue"
)

// Tree splits a square into four children only where points are dense, so
// downtown gets tiny cells and the countryside stays coarse. It lives in the
// memory of each search server and is built at start-up.
const (
	LeafCapacity = 100 // split a leaf that holds more than this (chapter value)
	maxDepth     = 20  // stops endless splitting when many points coincide
)

type Item struct {
	ID int
	P  domain.Point
}

type node struct {
	box   domain.Box
	depth int
	items []Item
	kids  *[4]*node
}

type Tree struct{ root *node }

func New() *Tree {
	return &Tree{root: &node{box: domain.Box{MinLat: -90, MaxLat: 90, MinLon: -180, MaxLon: 180}}}
}

// child returns the quadrant of n that p falls in.
func (n *node) child(p domain.Point) *node {
	i := 0
	if p.Lat >= (n.box.MinLat+n.box.MaxLat)/2 {
		i |= 2
	}
	if p.Lon >= (n.box.MinLon+n.box.MaxLon)/2 {
		i |= 1
	}
	return n.kids[i]
}

func (n *node) split() {
	b := n.box
	midLat, midLon := (b.MinLat+b.MaxLat)/2, (b.MinLon+b.MaxLon)/2
	boxes := [4]domain.Box{
		{MinLat: b.MinLat, MaxLat: midLat, MinLon: b.MinLon, MaxLon: midLon},
		{MinLat: b.MinLat, MaxLat: midLat, MinLon: midLon, MaxLon: b.MaxLon},
		{MinLat: midLat, MaxLat: b.MaxLat, MinLon: b.MinLon, MaxLon: midLon},
		{MinLat: midLat, MaxLat: b.MaxLat, MinLon: midLon, MaxLon: b.MaxLon},
	}
	n.kids = &[4]*node{}
	for i := range boxes {
		n.kids[i] = &node{box: boxes[i], depth: n.depth + 1}
	}
	for _, it := range n.items {
		c := n.child(it.P)
		c.items = append(c.items, it)
	}
	n.items = nil
}

func (t *Tree) Insert(id int, p domain.Point) {
	n := t.root
	for n.kids != nil {
		n = n.child(p)
	}
	n.items = append(n.items, Item{id, p})
	for len(n.items) > LeafCapacity && n.depth < maxDepth {
		n.split()
		n = n.child(p)
	}
}

// Remove deletes one point. Empty quadrants are kept; a periodic rebuild
// (the chapter's "incrementally rebuild") would reclaim them.
func (t *Tree) Remove(id int, p domain.Point) bool {
	n := t.root
	for n.kids != nil {
		n = n.child(p)
	}
	for i, it := range n.items {
		if it.ID == id {
			n.items = append(n.items[:i], n.items[i+1:]...)
			return true
		}
	}
	return false
}

// Search visits every point inside box, returning how many points it looked at.
func (t *Tree) Search(box domain.Box, fn func(Item)) (examined int) {
	var walk func(n *node)
	walk = func(n *node) {
		if !n.box.Intersects(box) {
			return // prune the whole subtree
		}
		if n.kids != nil {
			for _, c := range n.kids {
				walk(c)
			}
			return
		}
		for _, it := range n.items {
			examined++
			if box.Contains(it.P) {
				fn(it)
			}
		}
	}
	walk(t.root)
	return examined
}

// minDistance is a lower bound of the distance from p to anything in b.
func minDistance(p domain.Point, b domain.Box) float64 {
	lat := math.Max(b.MinLat, math.Min(p.Lat, b.MaxLat))
	if p.Lon >= b.MinLon && p.Lon <= b.MaxLon {
		return math.Abs(lat-p.Lat) * domain.MetersPerDeg
	}
	// Outside the longitude range: the closest point is on one of the two
	// meridian edges. On a sphere the closest latitude on a meridian bulges
	// towards the pole, so compute it rather than just clamping.
	best := math.Inf(1)
	for _, lon := range [2]float64{b.MinLon, b.MaxLon} {
		dLon := (lon - p.Lon) * math.Pi / 180
		bulge := math.Atan2(math.Sin(p.Lat*math.Pi/180), math.Cos(p.Lat*math.Pi/180)*math.Cos(dLon)) * 180 / math.Pi
		for _, la := range [3]float64{b.MinLat, b.MaxLat, math.Max(b.MinLat, math.Min(bulge, b.MaxLat))} {
			best = math.Min(best, domain.Distance(p, domain.Point{Lat: la, Lon: lon}))
		}
	}
	return best
}

// Nearest returns the k closest points (best-first search). Nodes and points
// share one priority queue ordered by distance; when a point reaches the front,
// nothing unexplored can be closer than it. No radius is needed, which is why
// quadtrees answer "closest gas station" naturally.
func (t *Tree) Nearest(p domain.Point, k int) (hits []domain.Hit, examined int) {
	type entry struct {
		d    float64
		node *node
		id   int
	}
	h := pqueue.New(func(a, b entry) bool { return a.d < b.d })
	h.Push(entry{node: t.root})
	for h.Len() > 0 && len(hits) < k {
		e := h.Pop()
		switch {
		case e.node == nil:
			hits = append(hits, domain.Hit{ID: e.id, Meters: e.d})
		case e.node.kids != nil:
			for _, c := range e.node.kids {
				h.Push(entry{d: minDistance(p, c.box), node: c})
			}
		default:
			for _, it := range e.node.items {
				examined++
				h.Push(entry{d: domain.Distance(p, it.P), id: it.ID})
			}
		}
	}
	return hits, examined
}

type TreeStats struct{ Nodes, Leaves, Points, MaxDepth, Bytes int }

func (t *Tree) Stats() (s TreeStats) {
	var walk func(n *node)
	walk = func(n *node) {
		s.Nodes++
		s.MaxDepth = max(s.MaxDepth, n.depth)
		if n.kids == nil {
			s.Leaves++
			s.Points += len(n.items)
			return
		}
		for _, c := range n.kids {
			walk(c)
		}
	}
	walk(t.root)
	// node: box(32B) + depth + slice header + pointer ~ 72B; point ~ 24B.
	s.Bytes = s.Nodes*72 + s.Points*24
	return s
}
