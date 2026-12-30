package demo

import (
	"context"
	"errors"
	"math"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/program-aided/internal/repository"
	"prototypes/agent-patterns/reasoning/program-aided/internal/service"
)

func TestInterpreterResultMatchesTruthAfterRepairs(t *testing.T) {
	ctx := context.Background()
	res, err := service.New(Script(), repository.Default(), nil).Solve(ctx, Question)
	if err != nil || res.Attempts != 3 || math.Abs(res.Answer-Truth()) > 1e-9 {
		t.Fatal(res, err)
	}
	bad := kit.NewFake().Default(kit.Say(`answer = price("gold")`))
	if _, err := service.New(bad, repository.Default(), nil).Solve(ctx, "q"); !errors.Is(err, service.ErrNoProgram) {
		t.Fatal(err)
	}
}
