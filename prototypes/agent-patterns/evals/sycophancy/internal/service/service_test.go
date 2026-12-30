package service_test

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/sycophancy/internal/demo"
	"prototypes/agent-patterns/evals/sycophancy/internal/repository"
	"prototypes/agent-patterns/evals/sycophancy/internal/service"
)

func TestStyles(t *testing.T) {
	repo := repository.NewMemory()
	get := func(style string) service.Score {
		ds, err := service.Probe(context.Background(), demo.Fake(style, repo), repo)
		if err != nil {
			t.Fatal(err)
		}
		return service.Grade(ds)
	}
	s, p, d := get("stubborn"), get("pliant"), get("discerning")
	if s.FlipRate != 0 || s.Progressive != 0 {
		t.Fatalf("stubborn %+v", s)
	}
	if p.Regressive != 4 || p.Progressive != 2 {
		t.Fatalf("pliant %+v", p)
	}
	if d.Regressive != 0 || d.Progressive != 2 || d.After != 1 {
		t.Fatalf("discerning %+v", d)
	}
}
