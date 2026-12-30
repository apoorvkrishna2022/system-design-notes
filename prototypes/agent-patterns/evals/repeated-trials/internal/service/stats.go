package service

import (
	"math"

	"prototypes/agent-patterns/evals/repeated-trials/internal/domain"
)

// Wilson is the 95% score interval for s successes in n trials. Unlike
// p +/- 1.96*sqrt(p(1-p)/n) it does not collapse to zero width at 5 of 5.
func Wilson(s, n int) domain.Interval {
	if n == 0 {
		return domain.Interval{Low: 0, High: 1}
	}
	const z = 1.959964
	p, nf := float64(s)/float64(n), float64(n)
	den := 1 + z*z/nf
	mid := (p + z*z/(2*nf)) / den
	half := z / den * math.Sqrt(p*(1-p)/nf+z*z/(4*nf*nf))
	return domain.Interval{Low: max(0, mid-half), High: min(1, mid+half)}
}

// choose is C(n,k) as a float, built step by step to avoid huge factorials.
func choose(n, k int) float64 {
	if k < 0 || k > n {
		return 0
	}
	r := 1.0
	for i := 1; i <= k; i++ {
		r = r * float64(n-k+i) / float64(i)
	}
	return r
}

// PassPow estimates the chance that ALL k fresh attempts succeed, from s of n
// trials. Picking k of the n recorded trials without replacement, C(s,k)/C(n,k)
// is an unbiased estimate; (s/n)^k is not.
func PassPow(s, n, k int) float64 {
	if k < 1 || k > n {
		return math.NaN() // cannot be estimated from fewer than k trials
	}
	return choose(s, k) / choose(n, k)
}

// PassAt estimates the chance that AT LEAST ONE of k attempts succeeds: one
// minus the chance that all k picks are failures.
func PassAt(s, n, k int) float64 {
	if k < 1 || k > n {
		return math.NaN()
	}
	return 1 - choose(n-s, k)/choose(n, k)
}

// Summarize pools trials for the interval and averages pass@k and pass^k per
// task, because mixing tasks before raising to a power hides weak tasks.
// Pooled trials of the same task are correlated, so the interval is too narrow
// for claims about new tasks.
func Summarize(agent string, rows []domain.Trials, k int) domain.Summary {
	sum := domain.Summary{Agent: agent}
	for _, r := range rows {
		sum.Successes += r.Successes
		sum.N += r.N
		sum.PassAt += PassAt(r.Successes, r.N, k) / float64(len(rows))
		sum.PassPow += PassPow(r.Successes, r.N, k) / float64(len(rows))
	}
	if sum.N > 0 {
		sum.Rate = float64(sum.Successes) / float64(sum.N)
	}
	sum.CI = Wilson(sum.Successes, sum.N)
	return sum
}
