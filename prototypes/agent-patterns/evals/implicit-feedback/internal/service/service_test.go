package service

import (
	"testing"

	"prototypes/agent-patterns/evals/implicit-feedback/internal/domain"
)

func TestLevenshtein(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"kitten", "sitting", 3}, {"", "abc", 3}, {"same", "same", 0}, {"héllo", "hello", 1}} {
		if got := Levenshtein(c.a, c.b); got != c.want {
			t.Error(c.a, c.b, got)
		}
	}
}

func TestSignals(t *testing.T) {
	s := domain.Session{Variant: "A", Query: "reset my password", Next: "how to reset password", NextAfter: 30, Accepted: true, Answer: "x", Final: "x"}
	if Failed(s) == "" || Aggregate([]domain.Session{s}, "A").Succeeded != 0 {
		t.Fatal("rephrase missed")
	}
	s.NextAfter = 4000
	if Failed(s) != "" || Aggregate([]domain.Session{s}, "A").Succeeded != 1 {
		t.Fatal("late follow-up counted")
	}
}
