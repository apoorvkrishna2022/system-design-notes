// Package hashring is consistent hashing (chapter 5), used to choose which
// database shard holds a user's posts.
//
// Shards are placed at many pseudo-random points ("virtual nodes") on a circle
// of hash values. A key belongs to the first point clockwise from its own hash.
// Adding a shard therefore moves only the keys just before its new points,
// whereas "hash % n" would move almost all of them.
package hashring

import (
	"slices"
	"sort"
	"strconv"
)

// Hash is FNV-1a followed by a bit mixer. FNV alone leaves similar strings
// ("user1", "user2") close together on the ring; the mixer spreads them out.
func Hash(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := range len(s) {
		h = (h ^ uint64(s[i])) * 1099511628211
	}
	h = (h ^ h>>30) * 0xbf58476d1ce4e5b9
	h = (h ^ h>>27) * 0x94d049bb133111eb
	return h ^ h>>31
}

type point struct {
	hash  uint64
	shard int
}

// Ring maps keys to shard numbers. It is read-only once built.
type Ring struct{ points []point }

// New builds a ring for shards 0..shards-1.
func New(shards, virtualNodes int) *Ring {
	r := &Ring{}
	for s := range shards {
		for v := range virtualNodes {
			r.points = append(r.points, point{Hash("shard-" + strconv.Itoa(s) + "#" + strconv.Itoa(v)), s})
		}
	}
	slices.SortFunc(r.points, func(a, b point) int {
		if a.hash < b.hash {
			return -1
		}
		return 1
	})
	return r
}

// Shard returns the shard that owns key.
func (r *Ring) Shard(key string) int {
	h := Hash(key)
	i := sort.Search(len(r.points), func(i int) bool { return r.points[i].hash >= h })
	return r.points[i%len(r.points)].shard // past the end wraps to the start
}
