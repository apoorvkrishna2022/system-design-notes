package demo

import (
	"context"
	"testing"

	"prototypes/agent-patterns/reasoning/least-to-most/internal/repository"
	"prototypes/agent-patterns/reasoning/least-to-most/internal/service"
)

func TestInterpretAndScriptedChainAgree(t *testing.T) {
	if got := Interpret("jump and walk left twice"); got != "JUMP LTURN WALK LTURN WALK" {
		t.Fatal(got)
	}
	store := repository.NewMemory()
	got, err := service.New(Solver(), store, nil).Solve(context.Background(), Hard)
	if err != nil || got != Interpret(Hard) {
		t.Fatal(got, err)
	}
	got, err = service.New(Follower(), store, nil).Solve(context.Background(), Next)
	if err != nil || got != Interpret(Next) {
		t.Fatal(got, err)
	}
}
