package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/tree-of-thoughts/internal/domain"
	"prototypes/agent-patterns/reasoning/tree-of-thoughts/internal/repository"
)

func TestApplyRejectsIllegalSteps(t *testing.T) {
	for _, bad := range []string{"24 - 1", "4 - 4", "9 / 4", "os.Exit(1)", ""} {
		if _, _, err := domain.Apply([]int{4, 9}, bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestBudgetStopsSearch(t *testing.T) {
	fake := kit.NewFake().Default(kit.Say("4 + 9"))
	m := kit.Limit(fake, kit.NewBudget(kit.Limits{MaxCalls: 1}))
	_, err := New(m, repository.NewMemory(), nil, 3).Solve(context.Background(), []int{4, 9, 10, 13})
	if !errors.Is(err, kit.ErrBudget) {
		t.Fatal(err)
	}
}
