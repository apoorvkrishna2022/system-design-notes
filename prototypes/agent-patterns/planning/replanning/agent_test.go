package main

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func agent(m kit.Model, repo StockRepository) *Agent {
	return &Agent{Model: m, Tools: kit.NewRegistry(reserveTool(repo))}
}

func TestRecovers(t *testing.T) {
	repo := newStock(levels())
	out, err := agent(recovering(), repo).Run(context.Background(), goal)
	if err != nil || out.Replans != 1 || repo.Reserved() != 50 {
		t.Fatal(out, err, repo.Reserved())
	}
}

func TestRepeatedFailedStepStops(t *testing.T) {
	repo := newStock(levels())
	_, err := agent(stubborn(), repo).Run(context.Background(), goal)
	if !errors.Is(err, ErrNoProgress) || repo.Reserved() != 0 {
		t.Fatal(err, repo.Reserved())
	}
}

func TestReplanLimit(t *testing.T) {
	plan := func(q string) kit.Step {
		return kit.Say(`{"steps":[{"tool":"reserve","warehouse":"south","qty":` + q + `}]}`)
	}
	fake := kit.NewFake(plan("6"), plan("7"), plan("8"), plan("9"), plan("10"))
	out, err := agent(fake, newStock(levels())).Run(context.Background(), goal)
	if err == nil || out.Replans != maxReplans || len(fake.Calls()) != maxReplans+1 {
		t.Fatal(out, err, len(fake.Calls()))
	}
}

func TestGiveUp(t *testing.T) {
	fake := kit.NewFake(kit.Say(`{"steps":[],"give_up":"not enough stock"}`))
	if _, err := agent(fake, newStock(levels())).Run(context.Background(), goal); !errors.Is(err, ErrGiveUp) {
		t.Fatal(err)
	}
}
