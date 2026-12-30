package service

import "math"

// lossProbability is the chance that MORE than `tolerated` of n disks fail
// within the same window (binomial tail), with p = per-disk failure chance in
// that window. It assumes independent failures, which real life violates
// (same batch of disks, same rack), so treat the result as optimistic.
func lossProbability(n, tolerated int, p float64) float64 {
	sum := 0.0
	for i := tolerated + 1; i <= n; i++ {
		c := 1.0
		for j := 0; j < i; j++ {
			c = c * float64(n-j) / float64(j+1)
		}
		sum += c * math.Pow(p, float64(i)) * math.Pow(1-p, float64(n-i))
	}
	return sum
}

// yearlyNines: if broken disks are rebuilt within repairDays, data is lost
// only when too many fail inside one such window.
func YearlyNines(n, tolerated int, annualFailureRate, repairDays float64) float64 {
	p := annualFailureRate * repairDays / 365
	perYear := lossProbability(n, tolerated, p) * 365 / repairDays
	return -math.Log10(perYear)
}
