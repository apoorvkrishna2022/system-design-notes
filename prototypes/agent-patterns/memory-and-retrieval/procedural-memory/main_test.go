package main

import (
	"context"
	"errors"
	"io"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestSkillLifecycle(t *testing.T) {
	r, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if r[0].Replayed || !r[1].Replayed || r[1].ModelCalls != 0 || r[2].Replayed || r[2].Version != 2 || !r[3].Replayed {
		t.Fatalf("%+v", r)
	}
}

func TestFalseClaimIsNotSaved(t *testing.T) {
	repo := newSkills()
	_, err := handle(context.Background(), kit.NewFake(kit.Say("Refunded!")), repo, &desk{}, nil)
	if _, saved := repo.Get("refund-an-order"); !errors.Is(err, errFailed) || saved {
		t.Fatal(err, saved)
	}
}
