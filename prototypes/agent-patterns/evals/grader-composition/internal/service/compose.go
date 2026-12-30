package service

import (
	"context"

	"prototypes/agent-patterns/evals/grader-composition/internal/domain"
)

// Threshold is the weighted mean needed to pass.
const Threshold = 0.7

// Composition combines grader scores.
type Composition struct {
	Name    string
	Combine func([]Grader, []domain.Score) domain.Verdict
}

// Binary passes only if every grader gives full marks.
func Binary(_ []Grader, s []domain.Score) domain.Verdict {
	v := domain.Pass
	for _, x := range s {
		switch {
		case x.Known && x.Value < 1:
			return domain.Fail
		case !x.Known:
			v = domain.Review
		}
	}
	return v
}

// Weighted compares the weighted mean with Threshold. An unknown score counts as
// zero and as one, and if that changes the answer the run goes to review.
func Weighted(g []Grader, s []domain.Score) domain.Verdict {
	var lo, hi, total float64
	for i, x := range s {
		w := g[i].Weight
		total += w
		if x.Known {
			lo, hi = lo+w*x.Value, hi+w*x.Value
		} else {
			hi += w
		}
	}
	switch {
	case lo/total >= Threshold:
		return domain.Pass
	case hi/total < Threshold:
		return domain.Fail
	}
	return domain.Review
}

// Hybrid requires every gate, then applies the weighted mean.
func Hybrid(g []Grader, s []domain.Score) domain.Verdict {
	for i, x := range s {
		if g[i].Gate && (!x.Known || x.Value < 1) {
			if x.Known {
				return domain.Fail
			}
			return domain.Review
		}
	}
	return Weighted(g, s)
}

// Compositions lists the three ways.
func Compositions() []Composition {
	return []Composition{{"binary", Binary}, {"weighted", Weighted}, {"hybrid", Hybrid}}
}

// Score runs every grader once.
func Score(ctx context.Context, g []Grader, r domain.Run) ([]domain.Score, error) {
	var out []domain.Score
	for _, x := range g {
		v, known, err := x.Grade(ctx, r)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.Score{Grader: x.Name, Value: v, Known: known})
	}
	return out, nil
}
