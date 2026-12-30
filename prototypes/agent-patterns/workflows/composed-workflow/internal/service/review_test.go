package service

import (
	"context"
	"slices"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/composed-workflow/internal/domain"
)

func TestTrivialSkipsAndUnknownTriageDoesNot(t *testing.T) {
	f := kit.NewFake(kit.Say("TRIVIAL"))
	if _, err := Pipeline(f)(context.Background(), domain.Change{}); err != nil || len(f.Calls()) != 1 {
		t.Fatal(err, len(f.Calls()))
	}
	f = kit.NewFake().On("triage", kit.Say("probably trivial")).On("security", kit.Say("none")).On("logic", kit.Say("none"))
	if _, err := Pipeline(f)(context.Background(), domain.Change{}); err != nil || len(f.Calls()) != 3 {
		t.Fatal(err, len(f.Calls()))
	}
}

func TestVerifierCannotAdd(t *testing.T) {
	f := kit.NewFake().On("triage", kit.Say("CODE")).On("security", kit.Say("a, b")).On("logic", kit.Say("b")).
		On("verifier", kit.Say("b, invented"))
	got, err := Pipeline(f)(context.Background(), domain.Change{})
	if err != nil || !slices.Equal(got, []string{"b"}) {
		t.Fatal(got, err)
	}
}

func TestScore(t *testing.T) {
	r := func(context.Context, domain.Change) ([]string, error) { return []string{"a", "a", "x"}, nil }
	s, err := Evaluate(context.Background(), r, []domain.Change{{Bugs: []string{"a", "b"}}})
	if err != nil || s != (Score{Found: 1, Missed: 1, False: 1}) {
		t.Fatal(s, err)
	}
}
