package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestDemo(t *testing.T) {
	var out strings.Builder
	if err := run(context.Background(), &out, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"no successful work", "Not finished: 1 open", "version 2.3.1 under the MIT"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestInvariants(t *testing.T) {
	l := &List{Repo: &memoryTodos{}}
	if err := l.Replace([]Item{{"a", InProgress}, {"b", Pending}}); err != nil {
		t.Fatal(err)
	}
	for name, next := range map[string][]Item{
		"dropped":    {{"a", InProgress}},
		"two active": {{"a", InProgress}, {"b", InProgress}},
		"skip":       {{"a", InProgress}, {"b", Done}},
		"no work":    {{"a", Done}, {"b", Pending}},
		"duplicate":  {{"a", InProgress}, {"a", Pending}, {"b", Pending}},
	} {
		if l.Replace(next) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestGivesUpAfterNudges(t *testing.T) {
	fake := kit.NewFake().Default(kit.Say("done"))
	a := &Agent{Model: fake, Tools: tools(), List: &List{Repo: &memoryTodos{}}}
	_, err := a.Run(context.Background(), task, 20)
	if !errors.Is(err, ErrUnfinished) || len(fake.Calls()) != maxNudges+1 {
		t.Fatal(err, len(fake.Calls()))
	}
}
