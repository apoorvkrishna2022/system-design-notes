// Package repository stores the vote log (a seeded simulator).
package repository

import (
	"math"
	"math/rand/v2"

	"prototypes/agent-patterns/evals/arena-ranking/internal/domain"
)

// Votes is the gold data the eval reads. In production this is a versioned
// dataset store; here it is in memory so runs are deterministic.
type Votes interface {
	Models() []string
	Truth() []float64
	All() []domain.Vote
}

// Memory is the in-process implementation.
type Memory struct{}

// NewMemory returns the fixture repository.
func NewMemory() Memory { return Memory{} }

var names = []string{"atlas", "birch", "comet", "dune"}

// hidden true ratings used only to generate votes and to grade the rankings
var truth = []float64{1650, 1560, 1440, 1350}

// simulate draws votes from the hidden ratings. Matchmaking is skewed on
// purpose: comet mostly meets the weakest model, atlas mostly the second best.
func simulate(seed uint64) []domain.Vote {
	rng := rand.New(rand.NewPCG(seed, 7))
	schedule := []struct{ a, b, games int }{
		{2, 3, 600}, {0, 1, 600}, {0, 2, 60}, {1, 2, 60}, {1, 3, 40}, {0, 3, 40},
	}
	var out []domain.Vote
	for _, s := range schedule {
		for range s.games {
			pa := 1 / (1 + math.Pow(10, (truth[s.b]-truth[s.a])/400))
			v := domain.Vote{A: s.a, B: s.b}
			if rng.Float64() < pa {
				v.ScoreA = 1
			}
			out = append(out, v)
		}
	}
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// Models names the players.
func (Memory) Models() []string { return names }

// Truth is the hidden strength, known only because the votes are simulated.
func (Memory) Truth() []float64 { return truth }

// All returns the same seeded vote log every time.
func (Memory) All() []domain.Vote { return simulate(1) }
