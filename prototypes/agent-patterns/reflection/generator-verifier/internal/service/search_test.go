package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/generator-verifier/internal/domain"
	"prototypes/agent-patterns/reflection/generator-verifier/internal/repository"
)

var probs = repository.Memory{"d": {Spec: "double", Public: []domain.Case{{N: 2, Want: 4}},
	Hidden: []domain.Case{{N: 7777, Want: 15554}}}}

func TestHiddenTestsAreNotLeaked(t *testing.T) {
	fake := kit.NewFake().On("gen-1", kit.Say("4"), kit.Say("2*n"))
	got, attempts, err := Search{Model: fake, Problems: probs, Width: 1, Rounds: 3}.Run(context.Background(), "d")
	if err != nil || got != "2*n" || len(attempts) != 2 {
		t.Fatal(got, attempts, err)
	}
	p := fake.Calls()[1].Messages[0].Text
	if !strings.Contains(p, "hidden test") || strings.Contains(p, "7777") || strings.Contains(p, "15554") {
		t.Fatal(p)
	}
}

func TestNoSolution(t *testing.T) {
	fake := kit.NewFake().On("gen-1", kit.Say("n")).On("gen-2", kit.Say("x+"))
	got, _, err := Search{Model: fake, Problems: probs, Width: 2, Rounds: 1}.Run(context.Background(), "d")
	if !errors.Is(err, ErrNoSolution) || got != "" {
		t.Fatal(got, err)
	}
}
