// Package hashring is consistent hashing. With several collectors, each target
// must be scraped by exactly ONE. Collectors and targets are points on a
// circle and a target belongs to the next collector clockwise. When a
// collector dies only its own targets move; with hash % N nearly everything
// would be reshuffled. Each collector takes many "virtual" points so the
// shares come out even.
package hashring

import (
	"cmp"
	"slices"
	"strconv"
)

// Hash is FNV-1a followed by a bit mixer (the finaliser of MurmurHash3).
// FNV alone clusters similar strings such as "c1#1", "c1#2" on the ring.
func Hash(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint32(s[i])) * 16777619
	}
	h ^= h >> 16
	h *= 0x85ebca6b
	h ^= h >> 13
	h *= 0xc2b2ae35
	return h ^ h>>16
}

type point struct {
	hash  uint32
	owner string
}

type Ring struct{ points []point }

func New(owners []string, vnodes int) *Ring {
	r := &Ring{}
	for _, o := range owners {
		for i := range vnodes {
			r.points = append(r.points, point{Hash(o + "#" + strconv.Itoa(i)), o})
		}
	}
	slices.SortFunc(r.points, func(a, b point) int { return cmp.Compare(a.hash, b.hash) })
	return r
}

// Owner binary-searches for the first point at or after the key's hash.
func (r *Ring) Owner(key string) string {
	if len(r.points) == 0 {
		return ""
	}
	i, _ := slices.BinarySearchFunc(r.points, Hash(key), func(p point, h uint32) int { return cmp.Compare(p.hash, h) })
	return r.points[i%len(r.points)].owner
}
