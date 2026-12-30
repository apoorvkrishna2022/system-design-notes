// Package workload generates test traffic.
package workload

import (
	"math"
	"math/rand/v2"
	"strconv"
)

// Keys returns n distinct keys like "user:42".
func Keys(n int) []string {
	keys := make([]string, n)
	for i := range keys {
		keys[i] = "user:" + strconv.Itoa(i)
	}
	return keys
}

// Zipf draws requests where the k-th most popular key has weight
// 1/k^s, the classic shape of web traffic. It samples by building the
// cumulative distribution and binary-searching a uniform random number in it.
func Zipf(keys []string, n int, s float64, seed uint64) []string {
	cdf := make([]float64, len(keys))
	total := 0.0
	for i := range keys {
		total += 1 / math.Pow(float64(i+1), s)
		cdf[i] = total
	}
	rng := rand.New(rand.NewPCG(seed, seed))
	out := make([]string, n)
	for i := range out {
		x := rng.Float64() * total
		lo, hi := 0, len(cdf)-1
		for lo < hi {
			mid := (lo + hi) / 2
			if cdf[mid] < x {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		out[i] = keys[lo]
	}
	return out
}
