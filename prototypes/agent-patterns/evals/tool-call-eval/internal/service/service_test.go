package service_test

import (
	"context"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/tool-call-eval/internal/demo"
	"prototypes/agent-patterns/evals/tool-call-eval/internal/domain"
	"prototypes/agent-patterns/evals/tool-call-eval/internal/matching"
	"prototypes/agent-patterns/evals/tool-call-eval/internal/service"
)

func TestSuite(t *testing.T) {
	graders := []service.Grader{service.NameOnly{}, service.Exact{}, service.Structured{Tools: demo.Tools}}
	r, err := service.Run(context.Background(), demo.Script(), demo.Cases, demo.Tools, graders)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][3]bool{
		"casing":   {true, false, true},
		"swapped":  {true, false, false},
		"parallel": {true, false, true},
		"no-tool":  {true, false, false},
		"bad-type": {true, false, false},
		"made-up":  {false, false, false},
	}
	for _, res := range r.Results {
		var got [3]bool
		for i, v := range res.Verdicts {
			got[i] = v.Pass
		}
		if got != want[res.Case.ID] {
			t.Errorf("%s: got %v want %v (%s)", res.Case.ID, got, want[res.Case.ID], res.Verdicts[2].Reason)
		}
	}
}

func TestMatchingBeatsGreedy(t *testing.T) {
	ok := func(i, j int) bool { return i == 0 || j == 0 }
	if n := matching.Max(2, 2, ok); n != 2 {
		t.Fatalf("got %d", n)
	}
}

func TestExtraAndDuplicateCalls(t *testing.T) {
	g := service.Structured{Tools: demo.Tools}
	c := domain.Case{Expected: demo.Cases[0].Expected}
	one := kit.NewCall("get_weather", `{"city":"Pune"}`)
	if g.Grade(c, []kit.ToolCall{one, one}).Pass {
		t.Fatal("a duplicate call must not pass")
	}
}

func TestTruncatedReplyNeverPasses(t *testing.T) {
	fake := kit.NewFake(kit.StopWith(kit.StopMaxTokens, ""))
	r, err := service.Run(context.Background(), fake, demo.Cases[3:4], demo.Tools, []service.Grader{service.NameOnly{}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Results[0].Verdicts[0].Pass {
		t.Fatal("truncated reply passed")
	}
}
