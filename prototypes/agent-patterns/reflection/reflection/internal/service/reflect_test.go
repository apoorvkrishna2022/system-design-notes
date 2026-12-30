package service

import (
	"context"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestStops(t *testing.T) {
	no := kit.Say(`{"approved":false,"issues":["x"]}`)
	yes := kit.Say(`{"approved":true,"issues":[]}`)
	cases := []struct {
		name  string
		steps []kit.Step
		stop  StopCause
		draft string
	}{
		{"approved after revision", []kit.Step{kit.Say("a"), no, kit.Say("b"), yes}, Approved, "b"},
		{"stalled", []kit.Step{kit.Say("a"), no, kit.Say("a")}, Stalled, "a"},
		{"limit", []kit.Step{kit.Say("a"), no, kit.Say("b"), no}, MaxRounds, "b"},
		{"noise is not approval", []kit.Step{kit.Say("a"), kit.Say("LGTM"), kit.Say("LGTM")}, MaxRounds, "a"},
		{"approved with issues", []kit.Step{kit.Say("a"), kit.Say(`{"approved":true,"issues":["x"]}`), kit.Say("b"), yes}, Approved, "b"},
	}
	for _, c := range cases {
		res, err := Reflector{Model: kit.NewFake(c.steps...), MaxRounds: 2}.Run(context.Background(), "t")
		if err != nil || res.Stop != c.stop || res.Draft != c.draft {
			t.Errorf("%s: %+v, %v", c.name, res, err)
		}
	}
}
