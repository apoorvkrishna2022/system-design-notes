package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/chain-of-thought/internal/repository"
)

func TestCheckChain(t *testing.T) {
	if n, err := CheckChain("Step: 2 * 3 = 6\nAnswer: 6"); err != nil || n != 6 {
		t.Fatalf("good chain: %d %v", n, err)
	}
	for _, bad := range []string{"Answer: 6", "Step: 2 * 3 = 7\nAnswer: 7", "Step: 2 * 3 = 6\nAnswer: 9",
		"Step: 7 / 0 = 0\nAnswer: 0", "Step: rm -rf\nAnswer: 1", "Step: 1 + 1 = 2"} {
		if _, err := CheckChain(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestChainRepairsAndSendsTheError(t *testing.T) {
	fake := kit.NewFake(kit.Say("Step: 1 + 1 = 3\nAnswer: 3"), kit.Say("Step: 1 + 1 = 2\nAnswer: 2"))
	res, err := NewSolver(fake, repository.Default(), nil).Chain(context.Background(), "1+1?")
	if err != nil || res.Answer != 2 || res.Attempts != 2 || !res.Verified {
		t.Fatalf("%+v %v", res, err)
	}
	msgs := fake.Calls()[1].Messages
	if !strings.Contains(msgs[len(msgs)-1].Text, "step 1 is wrong") {
		t.Fatal("feedback not sent to the model")
	}
}

func TestChainGivesUp(t *testing.T) {
	fake := kit.NewFake().Default(kit.Say("Answer: 1"))
	_, err := NewSolver(fake, repository.Default(), nil).Chain(context.Background(), "q")
	if !errors.Is(err, ErrUnverified) || len(fake.Calls()) != 3 {
		t.Fatalf("err=%v calls=%d", err, len(fake.Calls()))
	}
}

func TestRefusalIsNotUsed(t *testing.T) {
	fake := kit.NewFake(kit.StopWith(kit.StopRefusal, "Answer: 1"))
	_, err := NewSolver(fake, repository.Default(), nil).Chain(context.Background(), "q")
	if !errors.Is(err, kit.ErrRefusal) {
		t.Fatal(err)
	}
}
