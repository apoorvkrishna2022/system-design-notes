// Package hashring decides which shard owns a key.
package hashring

import (
	"sort"
	"strconv"
)

// Hash64 is FNV-1a written out by hand, followed by a bit mixer.
// FNV-1a: xor in one byte, multiply by a large prime, repeat. It is fast and
// spreads keys well enough for sharding; it is NOT cryptographic.
// The final mix (borrowed from MurmurHash3) is needed because keys such as
// "shard-1#2" and "shard-1#3" differ in one byte and would otherwise land
// close together on the hash ring.
func Hash64(s string) uint64 {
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

// Partitioner decides which shard owns a key.
type Partitioner interface {
	Shard(key string) int
}

// Mod is the naive scheme: hash(key) % N. Changing N changes the
// answer for most keys, so adding one shard moves most of the data.
type Mod struct{ N int }

func (m Mod) Shard(key string) int { return int(Hash64(key) % uint64(m.N)) }

// Ring is consistent hashing (chapter 5): shards own many points on a circle
// and a key belongs to the first point clockwise from its hash. Adding a
// shard only steals the arcs just before its new points (about 1/N of keys).
type Ring struct {
	points []uint64
	owner  map[uint64]int
}

// New places vnodes virtual points per shard to even out the arc sizes.
func New(shards, vnodes int) *Ring {
	r := &Ring{owner: map[uint64]int{}}
	for s := 0; s < shards; s++ {
		for v := 0; v < vnodes; v++ {
			p := Hash64("shard-" + strconv.Itoa(s) + "#" + strconv.Itoa(v))
			r.points = append(r.points, p)
			r.owner[p] = s
		}
	}
	sort.Slice(r.points, func(i, j int) bool { return r.points[i] < r.points[j] })
	return r
}

func (r *Ring) Shard(key string) int {
	h := Hash64(key)
	i := sort.Search(len(r.points), func(i int) bool { return r.points[i] >= h })
	if i == len(r.points) {
		i = 0 // wrap around the circle
	}
	return r.owner[r.points[i]]
}

// MovedFraction reports how many of n keys change owner between a and b.
func MovedFraction(a, b Partitioner, n int) float64 {
	moved := 0
	for i := 0; i < n; i++ {
		k := "user-" + strconv.Itoa(i)
		if a.Shard(k) != b.Shard(k) {
			moved++
		}
	}
	return float64(moved) / float64(n)
}
