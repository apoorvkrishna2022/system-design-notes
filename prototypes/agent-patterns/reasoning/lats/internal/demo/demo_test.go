package demo

import (
	"context"
	"testing"

	"prototypes/agent-patterns/reasoning/lats/internal/repository"
	"prototypes/agent-patterns/reasoning/lats/internal/service"
)

func TestTreeSearchFindsWhatOneTrajectoryMisses(t *testing.T) {
	one := service.New(Script(), Env(), repository.NewTree(), nil)
	one.Iterations = 1
	if n, err := one.Run(context.Background()); err == nil || n.Reward >= 1 {
		t.Fatal(n, err)
	}
	n, err := service.New(Script(), Env(), repository.NewTree(), nil).Run(context.Background())
	if err != nil || n.Reward != 1 || n.Actions[1] != "buy c7" {
		t.Fatal(n, err)
	}
}
