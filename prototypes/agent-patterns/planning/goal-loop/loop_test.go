package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestConvergesWithFeedback(t *testing.T) {
	fake := kit.NewFake(kit.Say(first), kit.Say(second), kit.Say(third))
	plan, n, err := Loop(context.Background(), fake, nil)
	if err != nil || n != 3 || len(Verify(plan)) != 0 {
		t.Fatal(n, err)
	}
	if p := fake.Calls()[1].Messages[0].Text; !strings.Contains(p, "qa is not scheduled") {
		t.Fatal("feedback missing:", p)
	}
}

func TestStallAndLimit(t *testing.T) {
	if _, n, err := Loop(context.Background(), kit.NewFake(kit.Say(first), kit.Say(first)), nil); !errors.Is(err, ErrStalled) || n != 2 {
		t.Fatal(n, err)
	}
	fake := kit.NewFake(kit.Say("a"), kit.Say("b"), kit.Say("c"), kit.Say("d"), kit.Say("e"))
	if _, _, err := Loop(context.Background(), fake, nil); !errors.Is(err, ErrExhausted) || len(fake.Calls()) != maxIterations {
		t.Fatal(err)
	}
}

func TestVerify(t *testing.T) {
	got := strings.Join(Verify([]Place{{"keynote", 1, 2}, {"queues", 2, 2}, {"storage", 1, 2}, {"nap", 9, 9}}), "\n")
	for _, want := range []string{"share room", "ana gives", "must be after", "unknown talk", "qa is not scheduled"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}
