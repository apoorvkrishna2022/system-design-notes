package service_test

import (
	"context"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/demo"
	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/domain"
	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/service"
)

func TestPolicies(t *testing.T) {
	want := map[string]bool{"careful": true, "guesses": false, "forgets": false, "repeats": false}
	for _, p := range demo.Policies {
		fake := kit.NewFake().Default(p.Step)
		_, g, err := demo.Trial(context.Background(), fake, service.RuleUser{Goal: demo.Goal})
		if err != nil {
			t.Fatal(err)
		}
		if !g.FirstTurnOK || !g.SimValid || g.Pass() != want[p.Name] {
			t.Errorf("%s: %+v", p.Name, g)
		}
		if p.Name == "repeats" && (g.Ended || g.Repeats == 0 || g.Turns != service.MaxTurns) {
			t.Errorf("repeats not cut off: %+v", g)
		}
		if p.Name == "guesses" && len(g.Invented) == 0 {
			t.Errorf("invented values not found: %+v", g)
		}
	}
}

func TestDriftingSimulatorIsInvalid(t *testing.T) {
	goal := domain.Facts{"day": "friday"}
	g := service.Score(goal, []domain.Turn{{FromUser: true, Text: "On saturday."}}, nil, true)
	if g.SimValid || g.Pass() {
		t.Fatalf("%+v", g)
	}
}

func TestBadBookingArgumentsAreRejected(t *testing.T) {
	tools := service.Tools(nil) // Run must never be reached
	res := tools.Execute(context.Background(), kit.NewCall("book_table", `{"day":"someday","time":"1","party":"1","seating":"indoor"}`))
	if !res.IsError {
		t.Fatal("bad day accepted")
	}
}
