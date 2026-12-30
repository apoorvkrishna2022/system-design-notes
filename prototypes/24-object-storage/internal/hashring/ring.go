// Package hashring is consistent hashing with virtual nodes and failure domains.
//
// Nodes and keys are hashed onto a circle. A key is stored on the first nodes
// found walking clockwise from its position. Adding or removing a node only
// moves the keys next to its points; with "hash(key) % N" nearly every key
// would move. Each node gets many points (virtual nodes) to even out load.
package hashring

import (
	"slices"
	"sort"
	"strconv"
)

// Member is anything that can be placed on the ring.
type Member interface {
	comparable
	Name() string
	Domain() string // failure domain, e.g. a rack
	Alive() bool
}

// Hash is FNV-1a followed by a bit mixer (the splitmix64 finaliser).
// Plain FNV leaves similar strings close together on the ring; mixing
// spreads them.
func Hash(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * 1099511628211
	}
	h = (h ^ h>>30) * 0xbf58476d1ce4e5b9
	h = (h ^ h>>27) * 0x94d049bb133111eb
	return h ^ h>>31
}

type point[M Member] struct {
	hash   uint64
	member M
}

type Ring[M Member] struct{ points []point[M] }

func New[M Member](members []M, vnodes int) *Ring[M] {
	r := &Ring[M]{}
	for _, m := range members {
		for v := 0; v < vnodes; v++ {
			r.points = append(r.points, point[M]{Hash(m.Name() + "#" + strconv.Itoa(v)), m})
		}
	}
	sort.Slice(r.points, func(i, j int) bool { return r.points[i].hash < r.points[j].hash })
	return r
}

// Place picks n distinct healthy members for key, spreading them over failure
// domains: no rack gets a second piece until every rack that can has one, and
// so on. A whole rack can then burn and at most ceil(n/racks) pieces are lost.
// Members in exclude already hold a piece and count towards their rack.
func (r *Ring[M]) Place(key string, n int, exclude []M) []M {
	h := Hash(key)
	start := sort.Search(len(r.points), func(i int) bool { return r.points[i].hash >= h })
	perDomain := map[string]int{}
	for _, x := range exclude {
		perDomain[x.Domain()]++
	}
	var out []M
	for limit := 1; limit <= n+len(exclude) && len(out) < n; limit++ {
		for i := 0; i < len(r.points) && len(out) < n; i++ {
			m := r.points[(start+i)%len(r.points)].member
			if !m.Alive() || perDomain[m.Domain()] >= limit ||
				slices.Contains(out, m) || slices.Contains(exclude, m) {
				continue
			}
			out = append(out, m)
			perDomain[m.Domain()]++
		}
	}
	return out
}
