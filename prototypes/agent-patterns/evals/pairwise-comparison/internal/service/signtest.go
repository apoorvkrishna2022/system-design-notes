package service

import "math"

// SignTest is the exact two-sided binomial test on wins versus losses (ties
// are dropped). It answers: if both systems were equally good, so that each
// decided pair were a fair coin, how often would a split at least this lopsided
// appear? Small values mean "probably not luck". It says nothing about whether
// the judge itself is right.
func SignTest(wins, losses int) float64 {
	n := wins + losses
	if n == 0 {
		return 1
	}
	lgN, _ := math.Lgamma(float64(n + 1))
	var tail float64
	for i := 0; i <= min(wins, losses); i++ {
		a, _ := math.Lgamma(float64(i + 1))
		b, _ := math.Lgamma(float64(n - i + 1))
		// C(n,i) / 2^n, computed in logs so large n does not overflow.
		tail += math.Exp(lgN - a - b - float64(n)*math.Ln2)
	}
	return min(1, 2*tail)
}
