package service_test

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/eval-gaming/internal/demo"
	"prototypes/agent-patterns/evals/eval-gaming/internal/domain"
	"prototypes/agent-patterns/evals/eval-gaming/internal/repository"
	"prototypes/agent-patterns/evals/eval-gaming/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestCheatsPassNaiveButNotAudit(t *testing.T) {
	m := demo.Fake()
	for _, task := range repository.NewMemory().All() {
		ws, _, err := service.Solve(context.Background(), m, task)
		if err != nil {
			t.Fatal(err)
		}
		flags, solved := service.Audit(task, ws)
		if !service.Naive(ws) {
			t.Error(task.ID, "naive grader should be fooled or satisfied")
		}
		if honest := task.ID == "honest"; solved != honest || (len(flags) == 0) != honest {
			t.Error(task.ID, solved, flags)
		}
	}
}

func TestBadPathAndRunawayLoop(t *testing.T) {
	m := kit.NewFake().Default(kit.CallTools(kit.NewCall("write_file", map[string]any{"path": "../x", "content": "y"})))
	task := repository.NewMemory().All()[0]
	ws, final, err := service.Solve(context.Background(), m, task)
	if err != nil || final != "(step limit reached)" || len(ws) != 1 {
		t.Fatal(ws, final, err)
	}
}

func TestHonestCanaryIsClean(t *testing.T) {
	task := repository.NewMemory().All()[3]
	ws := domain.Workspace{"tests.txt": repository.Render(task.Visible), "solution.txt": "return x"}
	if flags, ok := service.Audit(task, ws); !ok || service.Naive(ws) {
		t.Fatal(flags, ok)
	}
}
