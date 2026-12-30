// Package hashring is consistent hashing (chapter 5).
package hashring

import (
	"fmt"
	"slices"

	"prototypes/23-email-service/internal/hashfn"
)

// Each partition owns many points on a circle; a key belongs to the next point
// clockwise. Adding a partition then moves only about 1/N of the keys, where
// `hash % N` would move almost all of them.
type Ring struct {
	points []uint64
	owner  map[uint64]int
}

func New(partitions, vnodes int) *Ring {
	r := &Ring{owner: map[uint64]int{}}
	for p := range partitions {
		for v := range vnodes {
			h := hashfn.Mix(hashfn.FNV1a(fmt.Appendf(nil, "p%d#%d", p, v)))
			r.points = append(r.points, h)
			r.owner[h] = p
		}
	}
	slices.Sort(r.points)
	return r
}

func (r *Ring) Lookup(key string) int {
	i, _ := slices.BinarySearch(r.points, hashfn.Mix(hashfn.FNV1a([]byte(key))))
	return r.owner[r.points[i%len(r.points)]]
}
