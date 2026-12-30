package service

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/shadow-canary/internal/domain"
	"prototypes/agent-patterns/evals/shadow-canary/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestShadowHasNoSideEffects(t *testing.T) {
	store := repository.NewMemory()
	r := &Release{Model: kit.NewFake().Default(kit.Say("EMAIL: hi")), Outbox: store, Candidate: Version{Name: "v2"}}
	if _, err := r.Shadow(context.Background(), store.Take(0, 5)); err != nil || store.Count() != 0 {
		t.Fatal(store.Count(), err)
	}
	if _, _, err := r.Stage(context.Background(), 100, store.Take(0, 5)); err != nil || store.Count() != 5 {
		t.Fatal(store.Count(), err)
	}
}

func TestBucketStickyAndSpread(t *testing.T) {
	n := 0
	for _, q := range repository.NewMemory().Take(0, 10000) {
		b := Bucket("v2", q.User)
		if b != Bucket("v2", q.User) {
			t.Fatal("not sticky")
		}
		if b < 10 {
			n++
		}
	}
	if n < 850 || n > 1150 {
		t.Fatal(n)
	}
}

func TestGate(t *testing.T) {
	base := domain.Metrics{N: 1000, Escalated: 10}
	for _, c := range []struct {
		cand domain.Metrics
		want Decision
	}{
		{domain.Metrics{N: 10, Invalid: 5}, Rollback},
		{domain.Metrics{N: 10}, Hold},
		{domain.Metrics{N: 500, Escalated: 60}, Rollback},
		{domain.Metrics{N: 500, Escalated: 5}, Advance},
	} {
		if got, why := Gate(base, c.cand, 100); got != c.want {
			t.Error(c.cand, got, why)
		}
	}
}
