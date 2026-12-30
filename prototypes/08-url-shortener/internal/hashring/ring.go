package hashring

// Consistent hash ring (chapter 5), used to shard the database.
//
// Shards and keys are hashed onto one circle; a key belongs to the first shard
// point clockwise from it. Adding a shard then moves only about 1/N of keys,
// where hash(key) % N would move nearly all. Each shard gets many "virtual
// node" points so that the arcs, and therefore the load, even out.

import (
	"prototypes/08-url-shortener/internal/hashfn"
	"slices"
	"strconv"
)

type point struct {
	hash  uint64
	shard int
}

type Ring struct{ points []point }

func New(shards, vnodes int) *Ring {
	r := &Ring{}
	for s := 0; s < shards; s++ {
		for v := 0; v < vnodes; v++ {
			h := hashfn.Mix64(hashfn.FNV64("shard-" + strconv.Itoa(s) + "#" + strconv.Itoa(v)))
			r.points = append(r.points, point{h, s})
		}
	}
	slices.SortFunc(r.points, func(a, b point) int {
		if a.hash < b.hash {
			return -1
		}
		if a.hash > b.hash {
			return 1
		}
		return a.shard - b.shard
	})
	return r
}

// Shard returns the owner of key by binary search for the next point.
func (r *Ring) Shard(key string) int {
	h := hashfn.Mix64(hashfn.FNV64(key))
	lo, hi := 0, len(r.points)
	for lo < hi {
		mid := (lo + hi) / 2
		if r.points[mid].hash < h {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return r.points[lo%len(r.points)].shard // wrap around the circle
}
