// Package demo narrates the scenarios. It only reads through the repository interface.
package demo

import (
	"fmt"
	"io"
	"math"
	"math/rand/v2"

	"prototypes/agent-patterns/evals/arena-ranking/internal/domain"
	"prototypes/agent-patterns/evals/arena-ranking/internal/repository"
	"prototypes/agent-patterns/evals/arena-ranking/internal/service"
)

// Run prints the demo, reading data from repo.
func Run(w io.Writer, repo repository.Votes) {
	names, truth, votes := repo.Models(), repo.Truth(), repo.All()
	fmt.Fprintf(w, "%d votes drawn from a seeded simulator (not real users or models).\n\n", len(votes))
	wr := service.WinRate(len(names), votes)
	elo := service.Elo(len(names), votes, 32)
	p, err := service.BradleyTerry(len(names), votes)
	if err != nil {
		fmt.Fprintln(w, err)
		return
	}
	bt := service.OnEloScale(p)
	lo, hi, _ := service.Bootstrap(len(names), votes, 200, 2)
	fmt.Fprintf(w, "%-6s %6s %9s %8s %8s   %s\n", "model", "truth", "win rate", "Elo k32", "BT", "BT 95% bootstrap")
	for i, n := range names {
		fmt.Fprintf(w, "%-6s %6.0f %9.3f %8.0f %8.0f   [%.0f, %.0f]\n", n, truth[i], wr[i], elo[i], bt[i], lo[i], hi[i])
	}
	if wr[2] > wr[1] {
		fmt.Fprintf(w, "\nFOOLED: win rate puts comet (%.3f) above birch (%.3f) because comet mostly played the weakest\n", wr[2], wr[1])
		fmt.Fprintln(w, "model. Bradley-Terry accounts for who was beaten and ranks birch higher.")
	}

	rng := rand.New(rand.NewPCG(3, 3))
	low, high := math.Inf(1), math.Inf(-1)
	shuffled := append([]domain.Vote(nil), votes...)
	for range 50 {
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		r := service.Elo(len(names), shuffled, 32)[0]
		low, high = math.Min(low, r), math.Max(high, r)
	}
	fmt.Fprintf(w, "\nElo order dependence: same votes, 50 shuffles, atlas ranges %.0f..%.0f. BT is identical every time.\n", low, high)

	fmt.Fprintln(w, "\nFailure case: a newcomer that has won its only 3 games.")
	extra := append(append([]domain.Vote(nil), votes...), domain.Vote{A: 4, B: 0, ScoreA: 1}, domain.Vote{A: 4, B: 1, ScoreA: 1}, domain.Vote{A: 4, B: 2, ScoreA: 1})
	if _, err := service.BradleyTerry(5, extra); err != nil {
		fmt.Fprintln(w, "  BT refuses:", err)
	}
	fmt.Fprintf(w, "  Elo happily gives it %.0f after 3 games; treat that as noise until it has lost or played more.\n", service.Elo(5, extra, 32)[4])
}
