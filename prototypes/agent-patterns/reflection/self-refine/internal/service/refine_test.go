package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/self-refine/internal/repository"
)

func fb(a, b, c string) kit.Step {
	return kit.Say(`{"scores":{"clarity":` + a + `,"specificity":` + b + `,"brevity":` + c + `},"advice":"x"}`)
}

func TestKeepsBestNotLast(t *testing.T) {
	fake := kit.NewFake(kit.Say("a"), fb("2", "2", "2"), kit.Say("b"), fb("4", "4", "4"),
		kit.Say("c"), fb("1", "1", "1"), kit.Say("d"), fb("999", "5", "5"))
	best, stop, err := Refiner{Model: fake, Drafts: &repository.Memory{}, Target: 15, MaxIter: 6, Patience: 2}.
		Run(context.Background(), "t")
	if err != nil || best.Text != "b" || best.Total != 12 || stop != "no improvement" {
		t.Fatal(best, stop, err)
	}
	calls := fake.Calls()
	last := calls[len(calls)-2].Messages[0].Text // the last refine prompt
	if !strings.Contains(last, `"a" total=6`) || !strings.Contains(last, `"c" total=3`) {
		t.Fatal("history missing:", last)
	}
}

func TestAllFeedbackUnusable(t *testing.T) {
	fake := kit.NewFake(kit.Say("a"), kit.Say("great"), kit.Say("b"), kit.Say("great"))
	_, _, err := Refiner{Model: fake, Drafts: &repository.Memory{}, Target: 15, MaxIter: 6, Patience: 2}.
		Run(context.Background(), "t")
	if !errors.Is(err, ErrNoScoredDraft) {
		t.Fatal(err)
	}
}
