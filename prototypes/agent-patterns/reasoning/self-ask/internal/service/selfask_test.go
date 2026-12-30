package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/self-ask/internal/repository"
)

func TestInventedAnswerIsReplacedBySearch(t *testing.T) {
	fake := kit.NewFake(
		kit.Say("Follow up: Where was Ines Varga born?\nIntermediate answer: Mars\nSo the final answer is: Mars"),
		kit.Say("So the final answer is: Karsk"),
	)
	res, err := New(fake, repository.Default(), nil).Ask(context.Background(), "q")
	if err != nil || res.Answer != "Karsk" {
		t.Fatal(res, err)
	}
	prompt := fake.Calls()[1].Messages[0].Text
	if strings.Contains(prompt, "Mars") || !strings.Contains(prompt, "born in Karsk") {
		t.Fatalf("prompt: %s", prompt)
	}
}

func TestLimitsAndFormat(t *testing.T) {
	a := New(kit.NewFake().Default(kit.Say("Follow up: x")), repository.Default(), nil)
	a.Max = 2
	if res, err := a.Ask(context.Background(), "q"); !errors.Is(err, ErrMaxFollowUps) || len(res.FollowUps) != 2 {
		t.Fatal(res, err)
	}
	if _, err := New(kit.NewFake(kit.Say("hmm")), repository.Default(), nil).Ask(context.Background(), "q"); !errors.Is(err, ErrFormat) {
		t.Fatal(err)
	}
}
