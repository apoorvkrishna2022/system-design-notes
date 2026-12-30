package hashring

import (
	"maps"
	"slices"
	"strconv"
)

// Point is one virtual node: a position on the ring and the physical node that
// owns it.
type Point struct {
	Pos  uint32
	Node string
}

// Ring is a consistent-hash ring. The "circle" is just a slice of points
// sorted by position; walking clockwise means moving to the next index and
// wrapping from the end back to 0.
type Ring struct {
	hash    HashFunc
	vnodes  int            // virtual nodes per unit of weight
	weights map[string]int // physical node -> capacity weight
	points  []Point        // sorted by pos
}

// NewRing builds an empty ring with vnodes virtual nodes per unit of weight.
func NewRing(vnodes int, hash HashFunc) *Ring {
	if hash == nil {
		hash = Hash
	}
	return &Ring{hash: hash, vnodes: max(vnodes, 1), weights: map[string]int{}}
}

// Add places weight*vnodes points for node on the ring. A node with twice the
// memory gets weight 2, so twice the points, so about twice the keys.
func (r *Ring) Add(node string, weight int) {
	r.weights[node] = max(weight, 1)
	r.rebuild()
}

// Remove takes all of a node's points off the ring. Only keys that sat in
// front of those points move (to the next point clockwise).
func (r *Ring) Remove(node string) {
	delete(r.weights, node)
	r.rebuild()
}

// rebuild recomputes every point. Because a point's position depends only on
// "node#i", rebuilding never moves the points of unchanged nodes, which is the
// whole trick behind minimal key movement.
func (r *Ring) rebuild() {
	r.points = r.points[:0]
	for node, w := range r.weights {
		for i := range w * r.vnodes {
			r.points = append(r.points, Point{r.hash(node + "#" + strconv.Itoa(i)), node})
		}
	}
	slices.SortFunc(r.points, func(a, b Point) int {
		switch {
		case a.Pos < b.Pos:
			return -1
		case a.Pos > b.Pos:
			return 1
		}
		// Two vnodes on the same position: break the tie by name so every
		// client builds the identical ring.
		if a.Node < b.Node {
			return -1
		}
		if a.Node > b.Node {
			return 1
		}
		return 0
	})
}

// Hash is the ring position of a key.
func (r *Ring) Hash(key string) uint32 { return r.hash(key) }

// Points returns every virtual node in ring order.
func (r *Ring) Points() []Point { return slices.Clone(r.points) }

// search returns the index of the first point at or clockwise of pos, using a
// hand-written binary search: O(log V) for V virtual nodes.
func (r *Ring) search(pos uint32) int {
	lo, hi := 0, len(r.points)
	for lo < hi {
		mid := (lo + hi) / 2
		if r.points[mid].Pos < pos {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == len(r.points) {
		return 0 // past the last point: wrap around the circle
	}
	return lo
}

// Lookup returns the node owning key.
func (r *Ring) Lookup(key string) string {
	if len(r.points) == 0 {
		return ""
	}
	return r.points[r.search(r.hash(key))].Node
}

// Successors returns up to n distinct physical nodes clockwise from key. The
// first is the owner; the rest are where replicas of a hot key would go.
func (r *Ring) Successors(key string, n int) []string {
	if len(r.points) == 0 {
		return nil
	}
	var out []string
	start := r.search(r.hash(key))
	for i := 0; i < len(r.points) && len(out) < n; i++ {
		node := r.points[(start+i)%len(r.points)].Node
		if !slices.Contains(out, node) {
			out = append(out, node)
		}
	}
	return out
}

// Ownership returns the fraction of the hash space each node is responsible
// for: every point owns the arc from its predecessor up to itself.
func (r *Ring) Ownership() map[string]float64 {
	own := map[string]float64{}
	for i, p := range r.points {
		prev := r.points[(i+len(r.points)-1)%len(r.points)].Pos
		arc := uint64(p.Pos - prev) // uint32 subtraction wraps correctly
		if len(r.points) == 1 {
			arc = 1 << 32
		}
		own[p.Node] += float64(arc) / float64(uint64(1)<<32)
	}
	return own
}

// Nodes lists the physical members in a stable order.
func (r *Ring) Nodes() []string { return slices.Sorted(maps.Keys(r.weights)) }
