// Package bloom is a bloom filter: a compact "have I seen this?" set.
package bloom

import (
	"math"

	"prototypes/09-web-crawler/internal/hashfn"
)

// Filter is a bit array. Adding sets k bits; a lookup checks the same k bits. A
// zero proves absence; all ones may be coincidence (a false positive). An exact
// set of billions of URLs does not fit in memory, this needs about 10 bits per
// URL at 1% error.
type Filter struct {
	Bits []uint64
	K    int
}

// New sizes the filter with m = -n ln p / (ln 2)^2 and k = (m/n) ln 2.
func New(n int, p float64) *Filter {
	m := uint64(math.Ceil(-float64(n) * math.Log(p) / (math.Ln2 * math.Ln2)))
	return &Filter{Bits: make([]uint64, (m+63)/64), K: max(1, int(math.Round(float64(m)/float64(n)*math.Ln2)))}
}

// walk visits the k positions of s, derived from one 64-bit hash by double
// hashing, and stops early if visit returns false.
func (f *Filter) walk(s string, visit func(word int, mask uint64) bool) {
	h := hashfn.Sum64(s)
	step := h>>32 | 1
	for i := 0; i < f.K; i++ {
		p := (h + uint64(i)*step) % uint64(len(f.Bits)*64)
		if !visit(int(p/64), 1<<(p%64)) {
			return
		}
	}
}

func (f *Filter) Add(s string) {
	f.walk(s, func(w int, m uint64) bool { f.Bits[w] |= m; return true })
}

func (f *Filter) MayContain(s string) bool {
	found := true
	f.walk(s, func(w int, m uint64) bool { found = f.Bits[w]&m != 0; return found })
	return found
}
