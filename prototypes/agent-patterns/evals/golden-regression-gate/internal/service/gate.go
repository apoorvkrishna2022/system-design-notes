// Package service runs the golden set and decides whether a change may ship.
package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"prototypes/agent-patterns/evals/golden-regression-gate/internal/domain"
	"prototypes/agent-patterns/evals/golden-regression-gate/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Suite runs prompts over the golden set and gates them on the baseline.
type Suite struct {
	golden    repository.Golden
	baselines repository.Baselines
	model     kit.Model
}

// NewSuite injects storage and the model under test.
func NewSuite(g repository.Golden, b repository.Baselines, m kit.Model) *Suite {
	return &Suite{g, b, m}
}

// Evaluate runs one prompt version over every example.
func (s *Suite) Evaluate(ctx context.Context, version, system string) (domain.Run, error) {
	run := domain.Run{PromptVersion: version, DatasetVersion: s.golden.Version(), Passed: map[string]bool{}}
	for _, ex := range s.golden.All() {
		reply, err := kit.Ask(ctx, s.model, version, system, ex.Text)
		if err != nil {
			return run, fmt.Errorf("%s: %w", ex.ID, err)
		}
		run.Passed[ex.ID] = strings.EqualFold(strings.TrimSpace(reply), ex.Want)
	}
	return run, nil
}

// NaiveGate ships whenever the average did not drop.
func NaiveGate(base, cand domain.Run) bool { return cand.Score() >= base.Score() }

// Gate compares case by case. maxBroken is how many non-critical regressions
// are tolerated, to allow for noise.
func Gate(examples []domain.Example, base, cand domain.Run, maxBroken int) domain.Decision {
	var d domain.Decision
	if base.DatasetVersion != cand.DatasetVersion {
		d.Reasons = []string{fmt.Sprintf("dataset changed (%s -> %s): re-run the baseline", base.DatasetVersion, cand.DatasetVersion)}
		return d
	}
	for _, ex := range examples {
		was, now := base.Passed[ex.ID], cand.Passed[ex.ID]
		switch {
		case !was && now:
			d.Fixed = append(d.Fixed, ex.ID)
		case was && !now:
			d.Broken = append(d.Broken, ex.ID)
		}
		if ex.Critical && !now {
			d.Reasons = append(d.Reasons, "critical case "+ex.ID+" fails")
		}
	}
	if len(d.Broken) > maxBroken {
		d.Reasons = append(d.Reasons, fmt.Sprintf("%d regressions (limit %d): %s", len(d.Broken), maxBroken, strings.Join(d.Broken, ",")))
	}
	if cand.Score() < base.Score() {
		d.Reasons = append(d.Reasons, "average dropped")
	}
	slices.Sort(d.Reasons)
	d.Ship = len(d.Reasons) == 0
	return d
}

// Submit evaluates a candidate, gates it, and promotes it to baseline only if
// it passes. The first run ever becomes the baseline.
func (s *Suite) Submit(ctx context.Context, version, system string) (domain.Run, domain.Run, domain.Decision, error) {
	cand, err := s.Evaluate(ctx, version, system)
	if err != nil {
		return domain.Run{}, cand, domain.Decision{}, err
	}
	base, err := s.baselines.Load()
	if errors.Is(err, repository.ErrNoBaseline) {
		return base, cand, domain.Decision{Ship: true}, s.baselines.Save(cand)
	}
	if err != nil {
		return base, cand, domain.Decision{}, err // fail closed on a corrupt baseline
	}
	d := Gate(s.golden.All(), base, cand, 1)
	if d.Ship {
		err = s.baselines.Save(cand)
	}
	return base, cand, d, err
}
