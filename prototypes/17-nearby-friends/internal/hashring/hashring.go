// Package hashring is a consistent hash ring with its own hash function.
package hashring

import (
	"slices"
	"strconv"
)

// Hash is FNV-1a followed by a bit mixer. FNV-1a: xor in a byte, multiply by
// a prime. The final shifts/multiplies (from MurmurHash3) spread similar keys
// ("node#1", "node#2") evenly around the ring. Not cryptographic.
func Hash(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	return h
}

type point struct {
	h    uint64
	node string
}

// Ring is a consistent hash ring. Each node owns many points ("virtual nodes");
// a key belongs to the first point clockwise from its hash. Adding or removing
// a node only moves the keys next to that node's points, about 1/N of them.
type Ring struct{ points []point }

const vnodes = 160

func New(nodes []string) *Ring {
	r := &Ring{}
	for _, n := range nodes {
		for i := 0; i < vnodes; i++ {
			r.points = append(r.points, point{Hash(n + "#" + strconv.Itoa(i)), n})
		}
	}
	slices.SortFunc(r.points, func(a, b point) int {
		if a.h < b.h {
			return -1
		}
		if a.h > b.h {
			return 1
		}
		return 0
	})
	return r
}

// Owner returns the node responsible for key, or "" for an empty ring.
func (r *Ring) Owner(key string) string {
	if len(r.points) == 0 {
		return ""
	}
	h := Hash(key)
	lo, hi := 0, len(r.points)
	for lo < hi { // first point with hash >= h
		mid := (lo + hi) / 2
		if r.points[mid].h < h {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return r.points[lo%len(r.points)].node // wrap past the top to the start
}

// Modulo is the naive alternative: changing n remaps almost every key.
func Modulo(key string, n int) int { return int(Hash(key) % uint64(n)) }
