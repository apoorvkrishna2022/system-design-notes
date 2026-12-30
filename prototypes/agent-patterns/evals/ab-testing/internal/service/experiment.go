// Package service assigns users, runs the experiment and analyses it.
package service

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"strings"

	"prototypes/agent-patterns/evals/ab-testing/internal/domain"
	"prototypes/agent-patterns/evals/ab-testing/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Assign hashes experiment and user into [0,1). It is sticky (same user, same
// variant, with no stored state) and independent between experiments.
func Assign(experiment, userID string, shareB float64) string {
	h := sha256.Sum256([]byte(experiment + "\x00" + userID))
	if float64(binary.BigEndian.Uint64(h[:8])>>11)/(1<<53) < shareB {
		return "B"
	}
	return "A"
}

// Replies asks each variant's prompt for one reply per ticket type and checks
// it with code. It returns ok[variant][ticket].
func Replies(ctx context.Context, m kit.Model, prompts map[string]string, tickets []domain.Ticket) (map[string]map[string]bool, error) {
	out := map[string]map[string]bool{}
	for _, v := range []string{"A", "B"} {
		out[v] = map[string]bool{}
		for _, t := range tickets {
			reply, err := kit.Ask(ctx, m, v, prompts[v], t.Text)
			if err != nil {
				return nil, fmt.Errorf("variant %s %s: %w", v, t.ID, err)
			}
			out[v][t.ID] = strings.Contains(strings.ToLower(reply), t.Need)
		}
	}
	return out, nil
}

// Traffic simulates users. It is a model of the world, not data: a reply that
// contains the needed step solves the problem with probability goodRate,
// otherwise with probability badRate.
type Traffic struct {
	Tickets           []domain.Ticket
	OK                map[string]map[string]bool
	GoodRate, BadRate float64
}

// Run sends users [0,n) through the experiment.
func (tr Traffic) Run(store repository.Exposures, n int, shareB float64, seed uint64) {
	rng := rand.New(rand.NewPCG(seed, 1))
	for i := range n {
		id := fmt.Sprintf("u%d", i)
		v := Assign("reply-prompt", id, shareB)
		t := tr.Tickets[rng.IntN(len(tr.Tickets))]
		p := tr.BadRate
		if tr.OK[v][t.ID] {
			p = tr.GoodRate
		}
		store.Record(id, v, rng.Float64() < p)
	}
}

// Peek runs A/A tests (no real difference) and counts how often a "winner"
// appears when the p-value is checked at every look and testing stops at the
// first p < alpha.
func Peek(runs, looks, usersPerLook int, alpha float64, seed uint64) float64 {
	rng := rand.New(rand.NewPCG(seed, 2))
	winners := 0
	for range runs {
		var a, b domain.Arm
		for range looks {
			for range usersPerLook {
				for _, arm := range []*domain.Arm{&a, &b} {
					arm.Users++
					if rng.Float64() < 0.5 {
						arm.Successes++
					}
				}
			}
			if Analyze(a, b, 0.5).P < alpha {
				winners++
				break
			}
		}
	}
	return float64(winners) / float64(runs)
}
