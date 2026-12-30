package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/react/internal/repository"
)

func TestErrorBecomesObservation(t *testing.T) {
	fake := kit.NewFake(
		kit.CallTools(kit.NewCall("shell", map[string]any{"cmd": "ls"})),
		kit.CallTools(kit.NewCall("divide", map[string]any{"a": 1, "b": 0})),
		kit.Say("done"),
	)
	run, err := New(fake, Tools(repository.Default()), nil).Ask(context.Background(), "q")
	if err != nil || run.Answer != "done" || len(run.Observations) != 0 {
		t.Fatalf("%+v %v", run, err)
	}
	for _, c := range fake.Calls()[1:] {
		if !c.Messages[len(c.Messages)-1].ToolResults[0].IsError {
			t.Fatal("expected an error observation")
		}
	}
}

func TestRepeatedActionStops(t *testing.T) {
	fake := kit.NewFake().Default(kit.CallTools(kit.NewCall("population", map[string]any{"town": "x"})))
	run, err := New(fake, Tools(repository.Default()), nil).Ask(context.Background(), "q")
	if !errors.Is(err, ErrStuck) || run.Steps != 4 {
		t.Fatalf("steps=%d err=%v", run.Steps, err)
	}
}

func TestStepLimit(t *testing.T) {
	i := 0
	fake := kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		i++
		return kit.CallTools(kit.NewCall("population", map[string]any{"town": fmt.Sprint(i)}))(req)
	})
	a := New(fake, Tools(repository.Default()), nil)
	a.MaxSteps = 3
	if _, err := a.Ask(context.Background(), "q"); !errors.Is(err, ErrMaxSteps) || i != 3 {
		t.Fatal(i, err)
	}
}

func TestTruncatedToolCallNotRun(t *testing.T) {
	fake := kit.NewFake(kit.StopWith(kit.StopMaxTokens, ""))
	if _, err := New(fake, Tools(repository.Default()), nil).Ask(context.Background(), "q"); !errors.Is(err, kit.ErrTruncated) {
		t.Fatal(err)
	}
}
