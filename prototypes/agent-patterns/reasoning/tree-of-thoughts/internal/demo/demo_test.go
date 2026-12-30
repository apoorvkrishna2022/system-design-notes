package demo

import (
	"context"
	"errors"
	"testing"

	"prototypes/agent-patterns/reasoning/tree-of-thoughts/internal/repository"
	"prototypes/agent-patterns/reasoning/tree-of-thoughts/internal/service"
)

func TestWidthMatters(t *testing.T) {
	ctx := context.Background()
	_, err := service.New(Script(), repository.NewMemory(), nil, 1).Solve(ctx, Input)
	if !errors.Is(err, service.ErrNoSolution) {
		t.Fatal(err)
	}
	path, err := service.New(Script(), repository.NewMemory(), nil, 2).Solve(ctx, Input)
	if err != nil || len(path) != 4 || path[3].Numbers[0] != 24 {
		t.Fatal(path, err)
	}
}
