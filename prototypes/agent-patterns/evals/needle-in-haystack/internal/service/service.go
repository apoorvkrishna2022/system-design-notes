// Package service probes a model over a length x depth grid.
package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"prototypes/agent-patterns/evals/needle-in-haystack/internal/domain"
	"prototypes/agent-patterns/evals/needle-in-haystack/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// System asks for bare codes and an explicit "not found".
const System = "Answer with the requested code(s) only, space separated. If a code is not in the document reply NOT_FOUND for it."

// Value derives a distinct 6-digit code, so it cannot be guessed or memorised.
func Value(seed int) string { return fmt.Sprintf("%06d", (seed*7919+104729)%1000000) }

// Prompt puts the question after the document.
func Prompt(repo repository.Haystacks, p domain.Probe) string {
	keys := make([]string, len(p.Needles))
	for i, n := range p.Needles {
		keys[i] = n.Key
	}
	return repo.Document(p) + "\nQUESTION: codes for " + strings.Join(keys, ",")
}

// Exact gives the fraction of needles answered in the right position. A missing
// needle is correct only if the reply says NOT_FOUND. Extra tokens score zero.
func Exact(p domain.Probe, reply string) float64 {
	got := strings.Fields(reply)
	if len(got) != len(p.Needles) {
		return 0
	}
	right := 0
	for i, n := range p.Needles {
		want := n.Value
		if want == "" {
			want = "NOT_FOUND"
		}
		if got[i] == want {
			right++
		}
	}
	return float64(right) / float64(len(p.Needles))
}

// Contains is the naive scorer: a reply that lists many numbers still passes.
func Contains(p domain.Probe, reply string) bool {
	return !slices.ContainsFunc(p.Needles, func(n domain.Needle) bool { return !strings.Contains(reply, n.Value) })
}

// Ask runs one probe.
func Ask(ctx context.Context, m kit.Model, repo repository.Haystacks, p domain.Probe) (string, float64, error) {
	out, err := kit.Ask(ctx, m, "reader", System, Prompt(repo, p))
	if err != nil {
		return "", 0, err
	}
	return out, Exact(p, out), nil
}

// Grid runs one call per cell: rows are lengths, columns are depths.
func Grid(ctx context.Context, m kit.Model, repo repository.Haystacks) ([][]float64, error) {
	var grid [][]float64
	for li, words := range repo.Lengths() {
		var row []float64
		for di, d := range repo.Depths() {
			p := domain.Probe{Words: words, Needles: []domain.Needle{{Key: "vault", Value: Value(li*10 + di), Depth: d}}}
			_, s, err := Ask(ctx, m, repo, p)
			if err != nil {
				return nil, err
			}
			row = append(row, s)
		}
		grid = append(grid, row)
	}
	return grid, nil
}
