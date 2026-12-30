package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// Each independent task waits for the other two: this only completes if all
// three really run at the same time. No timing thresholds.
func TestIndependentTasksRunTogether(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(3)
	tasks := []Task{{ID: 1, Tool: "w"}, {ID: 2, Tool: "w"}, {ID: 3, Tool: "w"},
		{ID: 4, Tool: "join", Args: []string{"$1", "$2", "$3"}, Deps: []int{1, 2, 3}}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res := Schedule(ctx, tasks, func(ctx context.Context, tool string, in []string) (string, error) {
		if tool == "join" {
			return strings.Join(in, "+"), nil
		}
		wg.Done()
		all := make(chan struct{})
		go func() { wg.Wait(); close(all) }()
		select {
		case <-all:
			return "x", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	})
	if res[4].Output != "x+x+x" {
		t.Fatal(res[4])
	}
}

func TestFailureSkipsDescendantsOnly(t *testing.T) {
	tasks := []Task{{ID: 1, Tool: "bad"}, {ID: 2, Tool: "ok"},
		{ID: 3, Tool: "ok", Deps: []int{1}}, {ID: 4, Tool: "ok", Deps: []int{3}}}
	res := Schedule(context.Background(), tasks, func(_ context.Context, tool string, _ []string) (string, error) {
		if tool == "bad" {
			return "", errors.New("boom")
		}
		return "fine", nil
	})
	if res[2].Err != nil || !res[3].Skipped || !res[4].Skipped {
		t.Fatal(res)
	}
}

func TestValidate(t *testing.T) {
	for name, tasks := range map[string][]Task{
		"empty":      nil,
		"duplicate":  {{ID: 1}, {ID: 1}},
		"missing":    {{ID: 1, Deps: []int{9}}},
		"undeclared": {{ID: 1}, {ID: 2, Args: []string{"$1"}}},
		"cycle":      {{ID: 1, Deps: []int{2}}, {ID: 2, Deps: []int{1}}},
		"self":       {{ID: 1, Deps: []int{1}}},
	} {
		if Validate(tasks) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestAgent(t *testing.T) {
	a := &Agent{Model: scenario(plan("park")), Tools: tools(0)}
	got, _, err := a.Run(context.Background(), question)
	if err != nil || got != "15 bikes in total." {
		t.Fatal(got, err)
	}
}
