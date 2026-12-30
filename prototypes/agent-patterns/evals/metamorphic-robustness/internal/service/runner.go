// Package service runs metamorphic relations against a model.
package service

import (
	"context"
	"strings"

	"prototypes/agent-patterns/evals/metamorphic-robustness/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Classify asks the model and accepts only the two allowed words.
func Classify(ctx context.Context, m kit.Model, system, text string) (domain.Urgency, error) {
	out, err := kit.Ask(ctx, m, "classifier", system, text)
	if err != nil {
		return domain.Invalid, err
	}
	switch strings.ToLower(strings.TrimSpace(out)) {
	case "high":
		return domain.High, nil
	case "low":
		return domain.Low, nil
	}
	return domain.Invalid, nil
}

// Violation is one broken relation, kept with both inputs for debugging.
type Violation struct {
	Relation, Before, After string
	Got, Then               domain.Urgency
}

// Report is the result of one run.
type Report struct {
	Accuracy   float64 // on the labelled seeds: what a naive eval reports
	Checks     int
	Violations []Violation
}

// Run classifies each seed and each transformed seed. An invalid answer always
// counts as a violation.
func Run(ctx context.Context, m kit.Model, system string, seeds []domain.Ticket, rels []domain.Relation) (Report, error) {
	var rep Report
	right := 0
	for _, s := range seeds {
		base, err := Classify(ctx, m, system, s.Text)
		if err != nil {
			return rep, err
		}
		if base == s.Want {
			right++
		}
		for _, r := range rels {
			changed := r.Transform(s.Text)
			if changed == s.Text {
				continue // the relation does not apply, so it proves nothing
			}
			got, err := Classify(ctx, m, system, changed)
			if err != nil {
				return rep, err
			}
			rep.Checks++
			if base == domain.Invalid || got == domain.Invalid || !r.Holds(base, got) {
				rep.Violations = append(rep.Violations, Violation{r.Name, s.Text, changed, base, got})
			}
		}
	}
	if len(seeds) > 0 {
		rep.Accuracy = float64(right) / float64(len(seeds))
	}
	return rep, nil
}
