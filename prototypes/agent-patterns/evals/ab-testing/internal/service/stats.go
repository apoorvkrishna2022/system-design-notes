package service

import (
	"math"

	"prototypes/agent-patterns/evals/ab-testing/internal/domain"
)

// twoSided is the probability that a standard normal is at least |z| from zero.
func twoSided(z float64) float64 { return math.Erfc(math.Abs(z) / math.Sqrt2) }

// Analyze runs a two-proportion z-test. The test uses the pooled rate (the null
// hypothesis says both arms share one rate); the interval uses separate rates.
// wantB is the designed share of users in B.
func Analyze(a, b domain.Arm, wantB float64) domain.Result {
	r := domain.Result{A: a, B: b, Diff: b.Rate() - a.Rate(), P: 1, SRMP: SRM(a.Users, b.Users, wantB)}
	if a.Users == 0 || b.Users == 0 {
		r.Low, r.High = -1, 1
		return r
	}
	na, nb := float64(a.Users), float64(b.Users)
	pool := float64(a.Successes+b.Successes) / (na + nb)
	if se := math.Sqrt(pool * (1 - pool) * (1/na + 1/nb)); se > 0 {
		r.P = twoSided(r.Diff / se)
	}
	pa, pb := a.Rate(), b.Rate()
	half := 1.959964 * math.Sqrt(pa*(1-pa)/na+pb*(1-pb)/nb)
	r.Low, r.High = r.Diff-half, r.Diff+half
	return r
}

// SRM tests for "sample ratio mismatch": if the observed split is implausible
// under the design, assignment or logging is broken and results are void. With
// one degree of freedom the chi-square test equals a z-test.
func SRM(a, b int, wantB float64) float64 {
	n := float64(a + b)
	if n == 0 || wantB <= 0 || wantB >= 1 {
		return 1
	}
	return twoSided((float64(b) - n*wantB) / math.Sqrt(n*wantB*(1-wantB)))
}

// Decide turns a result into an action.
func Decide(r domain.Result) string {
	switch {
	case r.SRMP < 0.001:
		return "invalid: sample ratio mismatch, fix the experiment"
	case r.P >= 0.05:
		return "inconclusive: keep A"
	case r.Diff > 0:
		return "ship B"
	}
	return "keep A: B is worse"
}
