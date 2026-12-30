package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/lats/internal/domain"
	"prototypes/agent-patterns/reasoning/lats/internal/repository"
)

func env() Env {
	return Env{repository.Default(), domain.Task{Kind: "mug", Colour: "blue", MaxPrice: 15}}
}

func TestEnvRejectsBadActions(t *testing.T) {
	for _, bad := range []string{"", "rm -rf /", "buy zz", "search "} {
		if _, _, _, err := env().Act(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestBackpropagation(t *testing.T) {
	tree := repository.NewTree()
	root := tree.Add(domain.Node{})
	child := tree.Add(domain.Node{Parent: root.ID, Value: 0.8})
	s := New(nil, env(), tree, nil)
	s.backpropagate(child.ID, 0.4)
	if c := tree.Get(child.ID); c.Visits != 1 || c.Value < 0.59 || c.Value > 0.61 || tree.Get(root.ID).Visits != 1 {
		t.Fatalf("%+v", c)
	}
}

func TestIterationLimit(t *testing.T) {
	fake := kit.NewFake().Default(kit.Say("fly away"))
	s := New(fake, env(), repository.NewTree(), nil)
	s.Iterations = 3
	if _, err := s.Run(context.Background()); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if len(fake.Calls()) != 3 {
		t.Fatal(len(fake.Calls()))
	}
}
