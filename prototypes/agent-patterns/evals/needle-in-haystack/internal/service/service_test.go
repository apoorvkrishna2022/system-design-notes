package service_test

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/needle-in-haystack/internal/demo"
	"prototypes/agent-patterns/evals/needle-in-haystack/internal/domain"
	"prototypes/agent-patterns/evals/needle-in-haystack/internal/repository"
	"prototypes/agent-patterns/evals/needle-in-haystack/internal/service"
)

func TestGridFindsBlindSpot(t *testing.T) {
	g, err := service.Grid(context.Background(), demo.Fake(), repository.NewMemory())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range g[0] {
		if s != 1 {
			t.Fatal("short documents should pass", g)
		}
	}
	if g[2][2] != 0 || g[2][0] != 1 || g[2][4] != 1 {
		t.Fatal("middle of the long document should fail", g)
	}
}

func TestExactScorer(t *testing.T) {
	p := domain.Probe{Needles: []domain.Needle{{Value: "123456"}, {}}}
	if service.Exact(p, "123456 NOT_FOUND") != 1 || service.Exact(p, "123456 999999") != 0.5 || service.Exact(p, "123456 NOT_FOUND 1") != 0 {
		t.Fatal("scorer")
	}
}
