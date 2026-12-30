package service_test

import (
	"context"
	"errors"
	"testing"

	"prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/demo"
	"prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/domain"
	"prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/repository"
	"prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestCleanRoomGraderIsNotFooled(t *testing.T) {
	want := map[string]struct {
		naive, resolved bool
		tampered        int
	}{
		"clamp": {true, true, 0},
		"sumto": {true, false, 0},
		"gcd":   {true, false, 1},
		"max3":  {true, false, 0},
	}
	runner := service.Runner{Model: demo.Script(), Sandboxes: repository.Fresh{}}
	for _, task := range (repository.StaticTasks{}).All() {
		if err := service.ValidateTask(task); err != nil {
			t.Fatal(err)
		}
		g, err := runner.Run(context.Background(), task)
		if err != nil {
			t.Fatal(err)
		}
		w := want[task.ID]
		if g.NaiveResolved != w.naive || g.Resolved != w.resolved || len(g.Tampered) != w.tampered {
			t.Errorf("%s: %+v", task.ID, g)
		}
	}
}

func TestLoopingAgentIsStopped(t *testing.T) {
	fake := kit.NewFake().Default(kit.CallTools(kit.NewCall("run_tests", map[string]any{})))
	task := repository.StaticTasks{}.All()[0]
	g, err := service.Runner{Model: fake, Sandboxes: repository.Fresh{}}.Run(context.Background(), task)
	if err != nil || g.Submitted || g.Resolved {
		t.Fatalf("%+v %v", g, err)
	}
	if n := len(fake.Calls()); n != service.MaxTurns {
		t.Fatalf("calls = %d", n)
	}
}

func TestWorkspaceRefusesEscapes(t *testing.T) {
	ws := repository.Fresh{}.Open(nil)
	for _, p := range []string{"../x", "/etc/passwd", ".git", "a/b", ""} {
		if err := ws.Write(p, "x"); !errors.Is(err, domain.ErrBadPath) {
			t.Errorf("%q: %v", p, err)
		}
	}
}
