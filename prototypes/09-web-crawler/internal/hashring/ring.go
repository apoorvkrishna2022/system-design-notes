// Package hashring splits hosts across crawler machines with consistent
// hashing. A host must stay on one machine (which enforces its politeness), and
// losing a machine should move only that machine's hosts.
package hashring

import (
	"slices"
	"strconv"

	"prototypes/09-web-crawler/internal/hashfn"
)

// Ring places many points per node on a circle of 64-bit hashes; a key belongs
// to the first point clockwise from its own hash.
type Ring struct {
	hashes []uint64
	owner  map[uint64]string
}

func New(nodes []string, vnodes int) *Ring {
	r := &Ring{owner: map[uint64]string{}}
	for _, n := range nodes {
		for v := 0; v < vnodes; v++ {
			h := hashfn.Sum64(n + "#" + strconv.Itoa(v))
			r.hashes = append(r.hashes, h)
			r.owner[h] = n
		}
	}
	slices.Sort(r.hashes)
	return r
}

func (r *Ring) Node(key string) string {
	i, _ := slices.BinarySearch(r.hashes, hashfn.Sum64(key))
	return r.owner[r.hashes[i%len(r.hashes)]] // wrap around
}
