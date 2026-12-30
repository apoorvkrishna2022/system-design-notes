// Package service runs and compares evaluations.
package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"prototypes/agent-patterns/evals/eval-harness/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Hash names content: change one character and the version changes.
func Hash(v any) string {
	b, _ := json.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(b))[:10]
}

// Evaluate runs every case `trials` times. A model error fails the whole run:
// a half-finished run must not be compared as if it were complete.
func Evaluate(ctx context.Context, m kit.Model, name, prompt string, cases []domain.Case, trials int) (domain.Run, error) {
	if trials < 1 {
		return domain.Run{}, errors.New("trials must be at least 1")
	}
	r := domain.Run{Name: name, PromptHash: Hash(prompt), DatasetHash: Hash(cases), Trials: trials, Passes: map[string]int{}}
	for _, c := range cases {
		r.Passes[c.ID] = 0
		for range trials {
			out, err := kit.Ask(ctx, m, "subject", prompt, c.Input)
			if err != nil {
				return r, fmt.Errorf("case %s: %w", c.ID, err)
			}
			if strings.EqualFold(strings.TrimSpace(out), c.Want) {
				r.Passes[c.ID]++
			}
		}
	}
	return r, nil
}

// Diff is the case-by-case comparison of two runs.
type Diff struct {
	Before, After       float64 // pass rate over all trials
	Fixed, Broke, Flaky []string
	Block               bool
}

// ErrIncomparable means the runs did not test the same thing.
var ErrIncomparable = errors.New("runs are not comparable")

// Compare refuses runs over different datasets or trial counts. A case passes
// when most trials pass. Any broken critical case blocks the release, whatever
// the total says.
func Compare(a, b domain.Run, cases []domain.Case) (d Diff, err error) {
	if a.DatasetHash != b.DatasetHash || a.DatasetHash != Hash(cases) || a.Trials != b.Trials {
		return d, fmt.Errorf("%w: dataset %s/%s, trials %d/%d", ErrIncomparable, a.DatasetHash, b.DatasetHash, a.Trials, b.Trials)
	}
	total := float64(len(cases) * a.Trials)
	for _, c := range cases {
		x, y := a.Passes[c.ID], b.Passes[c.ID]
		d.Before += float64(x) / total
		d.After += float64(y) / total
		was, is := 2*x > a.Trials, 2*y > b.Trials
		switch {
		case was && !is:
			d.Broke = append(d.Broke, c.ID)
			d.Block = d.Block || c.Critical
		case !was && is:
			d.Fixed = append(d.Fixed, c.ID)
		}
		if y > 0 && y < b.Trials {
			d.Flaky = append(d.Flaky, c.ID)
		}
	}
	return d, nil
}
