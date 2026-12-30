package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/debate/internal/repository"
)

func run(verify func(int) bool, a, b, c string) (int, error) {
	f := kit.NewFake().On("a", kit.Say(a)).On("b", kit.Say(b)).On("c", kit.Say(c))
	v, err := Debate{Model: f, Debaters: []string{"a", "b", "c"}, Rounds: 1, Store: repository.NewMemory(), Verify: verify}.
		Run(context.Background(), "q")
	return v.Answer, err
}

func TestVoteVersusVerifier(t *testing.T) {
	if got, err := run(nil, "ANSWER: 10", "ANSWER: 10", "ANSWER: 5"); err != nil || got != 10 {
		t.Fatal(got, err)
	}
	five := func(n int) bool { return n == 5 }
	if got, err := run(five, "ANSWER: 10", "ANSWER: 10", "ANSWER: 5"); err != nil || got != 5 {
		t.Fatal(got, err)
	}
	if _, err := run(nil, "ANSWER: 1", "ANSWER: 2", "no idea"); !errors.Is(err, ErrUndecided) {
		t.Fatal(err)
	}
}

func TestTieIsNotAMajority(t *testing.T) {
	if _, err := run(nil, "ANSWER: 1", "ANSWER: 2", "ANSWER: 3"); !errors.Is(err, ErrUndecided) {
		t.Fatal(err)
	}
}
