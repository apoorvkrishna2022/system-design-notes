package service

import (
	"context"
	"errors"
	"testing"

	"prototypes/agent-patterns/evals/eval-harness/internal/domain"
	"prototypes/agent-patterns/evals/eval-harness/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestEvaluateCompareStore(t *testing.T) {
	cases := []domain.Case{{ID: "a", Want: "x"}, {ID: "b", Want: "y", Critical: true}}
	ctx := context.Background()
	say := func(s ...string) kit.Model {
		var steps []kit.Step
		for _, v := range s {
			steps = append(steps, kit.Say(v))
		}
		return kit.NewFake(steps...)
	}
	a, err1 := Evaluate(ctx, say("n", "y"), "a", "p1", cases, 1)
	b, err2 := Evaluate(ctx, say("X ", "n"), "b", "p2", cases, 1)
	d, err3 := Compare(a, b, cases)
	if err := errors.Join(err1, err2, err3); err != nil {
		t.Fatal(err)
	}
	if !d.Block || len(d.Fixed) != 1 || len(d.Broke) != 1 || d.Before != d.After {
		t.Fatalf("%+v", d)
	}
	repo := repository.NewFiles(t.TempDir())
	if err := repo.Save(a); err != nil {
		t.Fatal(err)
	}
	if repo.Save(a) == nil {
		t.Fatal("overwrote a run")
	}
	if got, err := repo.Load("a"); err != nil || got.Passes["b"] != 1 {
		t.Fatal(got, err)
	}
	if _, err := repo.Load("../a"); err == nil {
		t.Fatal("path escape")
	}
	b.Trials = 3
	if _, err := Compare(a, b, cases); !errors.Is(err, ErrIncomparable) {
		t.Fatal(err)
	}
	if _, err := Evaluate(ctx, say(), "c", "p", cases, 1); err == nil {
		t.Fatal("model error ignored")
	}
}
