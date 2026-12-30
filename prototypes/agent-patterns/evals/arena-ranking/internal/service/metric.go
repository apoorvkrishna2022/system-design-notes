// Package service holds Elo, Bradley-Terry and the bootstrap.
package service

import (
	"errors"
	"math"
	"math/rand/v2"
	"sort"

	"prototypes/agent-patterns/evals/arena-ranking/internal/domain"
)

// Elo processes votes one at a time: cheap and online, but the result depends
// on the order of the votes.
func Elo(n int, votes []domain.Vote, k float64) []float64 {
	r := make([]float64, n)
	for i := range r {
		r[i] = 1500
	}
	for _, v := range votes {
		expA := 1 / (1 + math.Pow(10, (r[v.B]-r[v.A])/400))
		d := k * (v.ScoreA - expA)
		r[v.A] += d
		r[v.B] -= d
	}
	return r
}

// ErrNoMLE means some group of players never loses to the rest, so maximum
// likelihood pushes its strength to infinity.
var ErrNoMLE = errors.New("bradley-terry: comparison graph is not strongly connected")

func wins(n int, votes []domain.Vote) [][]float64 {
	w := make([][]float64, n)
	for i := range w {
		w[i] = make([]float64, n)
	}
	for _, v := range votes {
		w[v.A][v.B] += v.ScoreA // a tie is half a win each
		w[v.B][v.A] += 1 - v.ScoreA
	}
	return w
}

// stronglyConnected: everyone reachable from player 0 along "beat" edges and
// along "lost to" edges.
func stronglyConnected(w [][]float64) bool {
	for _, reverse := range []bool{false, true} {
		seen := map[int]bool{0: true}
		stack := []int{0}
		for len(stack) > 0 {
			i := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for j := range w {
				e := w[i][j]
				if reverse {
					e = w[j][i]
				}
				if e > 0 && !seen[j] {
					seen[j] = true
					stack = append(stack, j)
				}
			}
		}
		if len(seen) != len(w) {
			return false
		}
	}
	return true
}

// BradleyTerry fits P(i beats j) = p_i/(p_i+p_j) to all votes at once using
// Zermelo's iteration p_i = W_i / sum_j (n_ij/(p_i+p_j)), renormalised to
// geometric mean 1. Order of votes does not matter.
func BradleyTerry(n int, votes []domain.Vote) ([]float64, error) {
	if n < 2 {
		return nil, ErrNoMLE
	}
	w := wins(n, votes)
	if !stronglyConnected(w) {
		return nil, ErrNoMLE
	}
	p := make([]float64, n)
	for i := range p {
		p[i] = 1
	}
	for iter := 0; iter < 10000; iter++ { // hard budget
		change := 0.0
		for i := range p {
			won, den := 0.0, 0.0
			for j := range p {
				if i != j {
					won += w[i][j]
					den += (w[i][j] + w[j][i]) / (p[i] + p[j])
				}
			}
			next := won / den
			change = math.Max(change, math.Abs(math.Log(next/p[i])))
			p[i] = next
		}
		g := 0.0
		for _, v := range p {
			g += math.Log(v) / float64(n)
		}
		for i := range p {
			p[i] /= math.Exp(g)
		}
		if change < 1e-10 {
			break
		}
	}
	return p, nil
}

// OnEloScale converts strengths to 400*log10 points centred on 1500.
func OnEloScale(p []float64) []float64 {
	out := make([]float64, len(p))
	for i, v := range p {
		out[i] = 1500 + 400*math.Log10(v)
	}
	return out
}

// Bootstrap resamples votes with replacement and returns a 95% percentile
// interval of each rating. Resamples with no MLE are skipped and counted.
func Bootstrap(n int, votes []domain.Vote, rounds int, seed uint64) (lo, hi []float64, skipped int) {
	rng := rand.New(rand.NewPCG(seed, 1))
	samples := make([][]float64, n)
	buf := make([]domain.Vote, len(votes))
	for range rounds {
		for i := range buf {
			buf[i] = votes[rng.IntN(len(votes))]
		}
		p, err := BradleyTerry(n, buf)
		if err != nil {
			skipped++
			continue
		}
		for i, r := range OnEloScale(p) {
			samples[i] = append(samples[i], r)
		}
	}
	lo, hi = make([]float64, n), make([]float64, n)
	for i, s := range samples {
		if len(s) == 0 {
			continue
		}
		sort.Float64s(s)
		lo[i] = s[int(0.025*float64(len(s)-1))]
		hi[i] = s[int(math.Ceil(0.975*float64(len(s)-1)))]
	}
	return lo, hi, skipped
}

// WinRate is the naive ranking: wins / games, blind to who the opponent was.
func WinRate(n int, votes []domain.Vote) []float64 {
	w, g := make([]float64, n), make([]float64, n)
	for _, v := range votes {
		w[v.A] += v.ScoreA
		w[v.B] += 1 - v.ScoreA
		g[v.A]++
		g[v.B]++
	}
	for i := range w {
		if g[i] > 0 {
			w[i] /= g[i]
		}
	}
	return w
}
