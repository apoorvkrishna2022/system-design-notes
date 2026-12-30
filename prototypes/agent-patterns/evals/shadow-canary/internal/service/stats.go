package service

import "math"

// fnv1a is the 64-bit FNV-1a hash, written out so that bucketing is visible: it
// spreads user ids evenly and gives the same user the same bucket every time.
func fnv1a(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

// Bucket maps a user to 0..99. The salt makes each release pick other users.
func Bucket(salt, user string) int { return int(fnv1a(salt+"/"+user) % 100) }

// ZScore is the two-proportion z statistic; positive means b's rate is higher.
func ZScore(badA, nA, badB, nB int) float64 {
	if nA == 0 || nB == 0 {
		return 0
	}
	pa, pb := float64(badA)/float64(nA), float64(badB)/float64(nB)
	p := float64(badA+badB) / float64(nA+nB)
	se := math.Sqrt(p * (1 - p) * (1/float64(nA) + 1/float64(nB)))
	if se == 0 {
		return 0
	}
	return (pb - pa) / se
}
