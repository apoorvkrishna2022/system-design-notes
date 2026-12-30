// Package simhash fingerprints documents so that similar texts get similar
// fingerprints, unlike an ordinary hash where one changed byte changes all.
package simhash

import (
	"math/bits"
	"strings"

	"prototypes/09-web-crawler/internal/hashfn"
)

// Of hashes every word triple to 64 bits; each triple votes +1 or -1 on each
// bit position and the fingerprint is the sign of each total. Changing a few
// words changes few votes, so few signs flip.
func Of(text string) uint64 {
	words := strings.Fields(strings.ToLower(text))
	var votes [64]int
	// Each distinct triple votes once. Otherwise repeated boilerplate (a menu
	// of "read more" links) outvotes the content and unrelated pages match.
	counted := map[uint64]bool{}
	for i := 0; i+3 <= len(words); i++ {
		h := hashfn.Sum64(strings.Join(words[i:i+3], " "))
		if counted[h] {
			continue
		}
		counted[h] = true
		for b := 0; b < 64; b++ {
			if h>>b&1 == 1 {
				votes[b]++
			} else {
				votes[b]--
			}
		}
	}
	var out uint64
	for b, v := range votes {
		if v > 0 {
			out |= 1 << b
		}
	}
	return out
}

// Distance is the number of differing bits (Hamming distance).
func Distance(a, b uint64) int { return bits.OnesCount64(a ^ b) }
