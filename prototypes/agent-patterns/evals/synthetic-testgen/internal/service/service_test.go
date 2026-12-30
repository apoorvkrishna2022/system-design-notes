package service

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/synthetic-testgen/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

var dims = []domain.Dimension{{Name: "a", Values: []string{"1", "2", "3"}}, {Name: "b", Values: []string{"x", "y", "z"}}}

func TestSampling(t *testing.T) {
	all := Product(dims, func(domain.Tuple) bool { return true })
	if len(all) != 9 {
		t.Fatal(len(all))
	}
	if c, n := PairCoverage(FarthestPoint(all, 9), all), len(FarthestPoint(all, 50)); c != 1 || n != 9 {
		t.Fatal(c, n)
	}
	s := FarthestPoint(all, 3)
	if distance(s[0], s[1]) != 2 || distance(s[1], s[2]) != 2 || distance(s[0], s[2]) != 2 {
		t.Fatal(s)
	}
}

func TestGenerateRejectsJunk(t *testing.T) {
	m := kit.NewFake(kit.Say("please cancel my plan"), kit.Say("please cancel my plan!"), kit.Say("  "))
	kept, rej, err := Generate(context.Background(), m, []domain.Tuple{{"a"}, {"b"}, {"c"}})
	if err != nil || len(kept) != 1 || len(rej) != 2 {
		t.Fatal(kept, rej, err)
	}
}
