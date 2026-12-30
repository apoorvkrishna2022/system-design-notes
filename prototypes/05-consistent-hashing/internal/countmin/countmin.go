// Package countmin is a count-min sketch: it estimates how often each key was
// seen using a fixed amount of memory, however many distinct keys there are.
package countmin

import (
	"math"
	"strconv"

	"prototypes/05-consistent-hashing/internal/hashring"
)

// Sketch is a few rows of counters. Each row hashes the key to one counter;
// collisions can only inflate a counter, so the minimum across rows is the best
// estimate (never an underestimate).
type Sketch struct {
	rows  [4][]uint32
	total uint32
}

// New creates a sketch with the given number of counters per row.
func New(width int) *Sketch {
	s := &Sketch{}
	for i := range s.rows {
		s.rows[i] = make([]uint32, width)
	}
	return s
}

// Add counts one occurrence and returns the new estimate.
func (s *Sketch) Add(key string) uint32 {
	s.total++
	est := uint32(math.MaxUint32)
	for i := range s.rows {
		// A different prefix per row gives independent-enough hash functions.
		idx := hashring.Hash(strconv.Itoa(i)+key) % uint32(len(s.rows[i]))
		s.rows[i][idx]++
		est = min(est, s.rows[i][idx])
	}
	return est
}

// Total is the number of Add calls.
func (s *Sketch) Total() uint32 { return s.total }
