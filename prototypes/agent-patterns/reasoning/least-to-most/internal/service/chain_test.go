package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/least-to-most/internal/repository"
)

func TestCheckPlan(t *testing.T) {
	q := "jump twice"
	if err := CheckPlan(q, []string{"jump", q}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]string{nil, {"jump"}, {"run", q}, {q, "jump", q}} {
		if CheckPlan(q, bad) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestEarlierSolutionsReachLaterPromptsAndCacheSkipsCalls(t *testing.T) {
	store := repository.NewMemory()
	fake := kit.NewFake(kit.Say("jump\njump twice"), kit.Say("JUMP"), kit.Say("JUMP JUMP"), kit.Say("jump\njump twice"))
	c := New(fake, store, nil)
	for range 2 {
		if got, err := c.Solve(context.Background(), "jump twice"); err != nil || got != "JUMP JUMP" {
			t.Fatal(got, err)
		}
	}
	calls := fake.Calls()
	if len(calls) != 4 || !strings.Contains(calls[2].Messages[0].Text, "jump = JUMP") {
		t.Fatalf("calls=%d", len(calls))
	}
}

func TestLostSubAnswerFails(t *testing.T) {
	fake := kit.NewFake(kit.Say("jump\njump twice"), kit.Say("JUMP")).Default(kit.Say("WALK"))
	_, err := New(fake, repository.NewMemory(), nil).Solve(context.Background(), "jump twice")
	if !errors.Is(err, ErrBadStep) {
		t.Fatal(err)
	}
}
