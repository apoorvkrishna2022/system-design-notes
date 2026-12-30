package bloom

// Bloom filter: a bit array answering "definitely not present" or "maybe
// present". Adding an item sets k bits; looking it up checks the same k bits.
// A zero bit proves the item was never added. All ones may be coincidence (a
// false positive), so a "maybe" must be confirmed against the database.
//
// It suits the shortener because most candidate codes are free: the filter
// says "definitely free" from a few bytes of memory and saves a DB round trip.

import (
	"math"
	"prototypes/08-url-shortener/internal/hashfn"
	"sync"
)

type Filter struct {
	mu   sync.RWMutex
	bits []uint64
	m    uint64 // number of bits
	k    int    // probes per item
}

// New sizes the filter for n items at false positive rate p using the
// standard formulas m = -n ln p / (ln 2)^2 and k = (m/n) ln 2.
func New(n int, p float64) *Filter {
	m := uint64(math.Ceil(-float64(n) * math.Log(p) / (math.Ln2 * math.Ln2)))
	k := max(1, int(math.Round(float64(m)/float64(n)*math.Ln2)))
	return &Filter{bits: make([]uint64, (m+63)/64), m: m, k: k}
}

// probe derives the i-th position from two hashes (double hashing), which
// behaves like k independent hash functions at the cost of two.
func (b *Filter) probe(h1, h2 uint64, i int) uint64 { return (h1 + uint64(i)*h2) % b.m }

func hashPair(s string) (uint64, uint64) {
	h := hashfn.FNV64(s)
	return hashfn.Mix64(h), hashfn.Mix64(h^0x9e3779b97f4a7c15) | 1
}

func (b *Filter) Add(s string) {
	h1, h2 := hashPair(s)
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := 0; i < b.k; i++ {
		p := b.probe(h1, h2, i)
		b.bits[p/64] |= 1 << (p % 64)
	}
}

func (b *Filter) MayContain(s string) bool {
	h1, h2 := hashPair(s)
	b.mu.RLock()
	defer b.mu.RUnlock()
	for i := 0; i < b.k; i++ {
		p := b.probe(h1, h2, i)
		if b.bits[p/64]&(1<<(p%64)) == 0 {
			return false
		}
	}
	return true
}

// SizeBytes is the memory held by the bit array.
func (b *Filter) SizeBytes() int { return len(b.bits) * 8 }
