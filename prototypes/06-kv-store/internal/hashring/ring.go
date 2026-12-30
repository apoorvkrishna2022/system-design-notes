// Package hashring partitions keys with consistent hashing (chapter 5 covers
// the algorithm in depth).
package hashring

import (
	"cmp"
	"slices"
	"strconv"
)

// Ring places virtual nodes on a circle of 64-bit positions.
type Ring struct {
	vnodes int
	points []point
	zone   map[string]string // node -> datacenter / availability zone
}

type point struct {
	pos  uint64
	node string
}

// New creates an empty ring with vnodes points per node.
func New(vnodes int) *Ring { return &Ring{vnodes: vnodes, zone: map[string]string{}} }

// Hash is FNV-1a followed by a bit mixer, so that similar strings land far
// apart.
func Hash(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	return h
}

// Add inserts a node's virtual nodes.
func (r *Ring) Add(node, zone string) {
	r.zone[node] = zone
	for i := range r.vnodes {
		r.points = append(r.points, point{Hash(node + "#" + strconv.Itoa(i)), node})
	}
	slices.SortFunc(r.points, func(a, b point) int {
		return cmp.Or(cmp.Compare(a.pos, b.pos), cmp.Compare(a.node, b.node))
	})
}

// walk lists every physical node in clockwise order from the key.
func (r *Ring) walk(key string) []string {
	h := Hash(key)
	lo, hi := 0, len(r.points) // binary search for the first point >= h
	for lo < hi {
		mid := (lo + hi) / 2
		if r.points[mid].pos < h {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	var out []string
	seen := map[string]bool{}
	for i := 0; i < len(r.points) && len(out) < len(r.zone); i++ {
		n := r.points[(lo+i)%len(r.points)].node // % wraps past the end
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// Preference returns the key's N home replicas and then the remaining nodes,
// which serve as fallbacks for sloppy quorum. Replicas are taken clockwise but
// skip a zone already used, so that losing one datacenter cannot lose every
// copy.
func (r *Ring) Preference(key string, n int) (home, fallback []string) {
	order := r.walk(key)
	used := map[string]bool{}
	for _, node := range order {
		if len(home) < n && !used[r.zone[node]] {
			home = append(home, node)
			used[r.zone[node]] = true
		}
	}
	for _, node := range order {
		if slices.Contains(home, node) {
			continue
		}
		if len(home) < n { // fewer zones than replicas: reuse zones
			home = append(home, node)
		} else {
			fallback = append(fallback, node)
		}
	}
	return home, fallback
}
