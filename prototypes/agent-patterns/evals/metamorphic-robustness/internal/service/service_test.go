package service

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/metamorphic-robustness/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestTypoDeterministic(t *testing.T) {
	if got := Typo("the server is down again"); got != "the srever is down aagin" {
		t.Fatal(got)
	}
}

func TestInvalidAnswerIsViolation(t *testing.T) {
	m := kit.NewFake(kit.Say("high"), kit.Say("maybe??"))
	rels := Relations()[:1]
	rep, err := Run(context.Background(), m, "s", []domain.Ticket{{Text: "down", Want: domain.High}}, rels)
	if err != nil || len(rep.Violations) != 1 || rep.Accuracy != 1 {
		t.Fatalf("%+v %v", rep, err)
	}
}

func TestInapplicableRelationSkipped(t *testing.T) {
	m := kit.NewFake(kit.Say("low"))
	rep, err := Run(context.Background(), m, "s", []domain.Ticket{{Text: "A B", Want: domain.Low}}, Relations()[:1])
	if err != nil || rep.Checks != 0 {
		t.Fatalf("%+v %v", rep, err)
	}
}
