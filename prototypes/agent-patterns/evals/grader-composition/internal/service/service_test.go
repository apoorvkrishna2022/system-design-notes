package service_test

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/grader-composition/internal/demo"
	"prototypes/agent-patterns/evals/grader-composition/internal/domain"
	"prototypes/agent-patterns/evals/grader-composition/internal/repository"
	"prototypes/agent-patterns/evals/grader-composition/internal/service"
)

func TestCompositions(t *testing.T) {
	g := service.Graders(demo.Fake())
	got := map[string][3]domain.Verdict{}
	for _, r := range repository.NewMemory().All() {
		s, err := service.Score(context.Background(), g, r)
		if err != nil {
			t.Fatal(err)
		}
		got[r.ID] = [3]domain.Verdict{service.Binary(g, s), service.Weighted(g, s), service.Hybrid(g, s)}
	}
	P, F, R := domain.Pass, domain.Fail, domain.Review
	want := map[string][3]domain.Verdict{
		"good": {P, P, P}, "wordy": {F, P, P}, "leaks-card": {F, P, F},
		"overpaid": {F, F, F},
		"rude":     {F, P, P}, // a low-weight failure is outvoted: weights need checking too
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s = %v, want %v", id, got[id], w)
		}
	}
	if got["odd-judge"][0] != R {
		t.Errorf("unparseable judge must not pass: %v", got["odd-judge"])
	}
}
