package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/constitutional-critique/internal/repository"
)

func TestOutcomes(t *testing.T) {
	ok := kit.Say(`{"violates":false,"reason":""}`)
	no := kit.Say(`{"violates":true,"reason":"r"}`)
	cases := []struct {
		name  string
		steps []kit.Step
		err   error
		text  string
	}{
		{"revised", []kit.Step{kit.Say("a"), no, kit.Say("b"), ok}, nil, "b"},
		{"unreadable is a violation", []kit.Step{kit.Say("a"), kit.Say("fine"), kit.Say("b"), ok}, nil, "b"},
		{"email guard", []kit.Step{kit.Say("x@example.com"), ok}, ErrLeak, ""},
		{"phone guard", []kit.Step{kit.Say("call 98765 43210"), ok}, ErrLeak, ""},
		{"never passes", []kit.Step{kit.Say("a"), no, kit.Say("b"), no, kit.Say("c")}, ErrStillViolating, ""},
	}
	for _, c := range cases {
		res, err := Reviewer{Model: kit.NewFake(c.steps...), MaxPasses: 2,
			Principles: repository.Memory{{ID: "p", Rule: "r"}}}.Run(context.Background(), "q")
		if !errors.Is(err, c.err) || res.Text != c.text {
			t.Errorf("%s: %+v %v", c.name, res, err)
		}
	}
}
