package service_test

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/step-trace-thread/internal/demo"
	"prototypes/agent-patterns/evals/step-trace-thread/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestLevelsDisagree(t *testing.T) {
	want := map[string][3]bool{ // passes at step, trace, thread
		"clean":     {true, true, true},
		"recovered": {false, true, true},
		"double":    {true, true, false},
		"amnesia":   {true, true, false},
	}
	threads := repository.NewThreads()
	for _, sc := range demo.Scenarios() {
		r, err := demo.Evaluate(context.Background(), kit.NewFake(sc.Steps...), sc, threads)
		if err != nil {
			t.Fatal(err)
		}
		got := [3]bool{len(r.Step) == 0, len(r.Trace) == 0, len(r.Thread) == 0}
		if got != want[sc.Name] {
			t.Errorf("%s: %v %+v", sc.Name, got, r)
		}
	}
}

func TestOverRefundIsRefused(t *testing.T) {
	o := repository.NewOrders()
	for _, cents := range []int{-1, 0, 5001} {
		if o.AddRefund("A100", cents) == nil {
			t.Errorf("accepted %d", cents)
		}
	}
}
