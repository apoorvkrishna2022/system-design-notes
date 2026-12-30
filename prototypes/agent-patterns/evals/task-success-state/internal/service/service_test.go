package service_test

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/task-success-state/internal/demo"
	"prototypes/agent-patterns/evals/task-success-state/internal/domain"
	"prototypes/agent-patterns/evals/task-success-state/internal/repository"
	"prototypes/agent-patterns/evals/task-success-state/internal/service"
)

func TestGraders(t *testing.T) {
	goal, err := service.Goal(demo.Seed, demo.Task.Gold)
	if err != nil {
		t.Fatal(err)
	}
	// reply-claims, target-only, state, success
	want := map[string][4]bool{
		"good":         {true, true, true, true},
		"recovers":     {true, true, true, true},
		"only-talks":   {true, false, false, false},
		"overreaches":  {true, true, false, false},
		"says-nothing": {true, true, true, false},
	}
	for _, b := range demo.Behaviours {
		repo := repository.NewMemory(demo.Seed...)
		reply, err := service.Solve(context.Background(), kit.NewFake(b.Steps...), service.Tools(repo), demo.Task.Prompt)
		if err != nil {
			t.Fatal(err)
		}
		g := service.Score(demo.Task, goal, repo, reply)
		if got := [4]bool{g.ReplyClaims, g.TargetOnly, g.State, g.Success}; got != want[b.Name] {
			t.Errorf("%s: got %v want %v", b.Name, got, want[b.Name])
		}
	}
}

func TestRulesAndIsolation(t *testing.T) {
	repo := repository.NewMemory(demo.Seed...)
	if err := service.Apply(repo, domain.Action{Kind: "cancel", OrderID: "A2"}); !errors.Is(err, domain.ErrNotPending) {
		t.Fatalf("got %v", err)
	}
	if _, err := service.Goal(demo.Seed, demo.Task.Gold); err != nil {
		t.Fatal(err)
	}
	if demo.Seed[0].Status != "pending" {
		t.Fatal("seed was mutated")
	}
}

func TestLoopIsBounded(t *testing.T) {
	fake := kit.NewFake().Default(kit.CallTools(kit.NewCall("list_orders", `{}`)))
	if _, err := service.Solve(context.Background(), fake, service.Tools(repository.NewMemory()), "x"); err == nil || len(fake.Calls()) != service.MaxTurns {
		t.Fatalf("err=%v calls=%d", err, len(fake.Calls()))
	}
}
