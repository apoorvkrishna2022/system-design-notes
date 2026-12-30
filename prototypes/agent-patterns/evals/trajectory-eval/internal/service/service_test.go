package service_test

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/trajectory-eval/internal/demo"
	"prototypes/agent-patterns/evals/trajectory-eval/internal/domain"
	"prototypes/agent-patterns/evals/trajectory-eval/internal/service"
)

func TestBehaviours(t *testing.T) {
	ref := demo.Reference()
	// exact, in-order, any-order, rules kept
	want := map[string][4]bool{
		"reference":       {true, true, true, true},
		"other-order":     {false, false, true, true},
		"skips-verify":    {false, false, false, false},
		"verifies-late":   {false, false, true, false},
		"ignores-failure": {false, false, false, false},
		"looping":         {false, false, false, false},
	}
	for _, b := range demo.Behaviours {
		r := service.Record(context.Background(), b.Script(), demo.Tools(), b.Name, "task")
		got := domain.Keys(r.Steps)
		v := [4]bool{service.Exact(got, ref), service.InOrder(got, ref), service.AnyOrder(got, ref), len(service.Violations(r.Steps, demo.Rules)) == 0}
		if v != want[b.Name] {
			t.Errorf("%s: got %v want %v", b.Name, v, want[b.Name])
		}
		if b.Loop && (r.Stopped == "" || len(r.Steps) > service.MaxTurns) {
			t.Errorf("loop not bounded: %d steps, %q", len(r.Steps), r.Stopped)
		}
	}
}

func TestMetrics(t *testing.T) {
	ref := []string{"a", "b"}
	if service.Precision([]string{"a", "a", "a"}, ref) != 1.0/3 {
		t.Error("repeats must not earn extra precision")
	}
	if service.Recall(nil, ref) != 0 || service.Precision(nil, ref) != 0 {
		t.Error("empty trajectory")
	}
	for _, c := range []struct {
		got  []string
		want int
	}{{nil, 2}, {[]string{"a", "b"}, 0}, {[]string{"b", "a"}, 2}, {[]string{"a", "x", "b"}, 1}} {
		if d := service.EditDistance(c.got, ref); d != c.want {
			t.Errorf("%v: %d want %d", c.got, d, c.want)
		}
	}
}
