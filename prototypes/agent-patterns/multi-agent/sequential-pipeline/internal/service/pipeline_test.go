package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/sequential-pipeline/internal/repository"
)

func TestGateStopsBadDataAndResumeSkipsDoneStages(t *testing.T) {
	bad := kit.Say(`{"items":[{"name":"a","amount":1}],"total":2}`)
	ok := func(string, string) error { return nil }
	fake := kit.NewFake().On("first", kit.Say("x")).On("second", bad, bad)
	store := repository.NewMemory()
	p := Pipeline{Model: fake, Artifacts: store, Retries: 1, Stages: []Stage{
		{agent.Agent{Name: "first"}, ok}, {agent.Agent{Name: "second"}, ExtractGate}}}
	if _, err := p.Run(context.Background(), "r", "in"); !errors.Is(err, ErrGate) {
		t.Fatal(err)
	}
	fake.On("second", kit.Say(`{"items":[{"name":"a","amount":2}],"total":2}`))
	if _, err := p.Run(context.Background(), "r", "in"); err != nil {
		t.Fatal(err)
	}
	if n := len(fake.Calls()); n != 4 {
		t.Fatalf("stage one must not rerun: %d calls", n)
	}
}

func TestCategoriseGateRejectsAlteredAmounts(t *testing.T) {
	in := `{"items":[{"name":"a","amount":2}],"total":2}`
	out := `{"items":[{"name":"a","amount":3,"category":"meals"}],"total":3}`
	if CategoriseGate(in, out) == nil {
		t.Fatal("altered amount accepted")
	}
}
