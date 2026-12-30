package service

import (
	"context"
	"math"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/human-review-queue/internal/domain"
)

func TestRouting(t *testing.T) {
	r := NewRouter(0, 1, "Rs 9000")
	for _, c := range []struct {
		out  string
		v    Verdict
		want domain.Reason
	}{
		{"Rs 9000 refund", Verdict{Clean: 3}, domain.HighRisk},
		{"x", Verdict{Flags: 1, Clean: 2}, domain.Uncertain},
		{"x", Verdict{Clean: 2, Unreadable: 1}, domain.Uncertain},
		{"x", Verdict{Flags: 3}, domain.Flagged},
		{"x", Verdict{Clean: 3}, ""},
	} {
		task, queued := r.Route("1", c.out, c.v)
		if queued != (c.want != "") || queued && task.Reason != c.want {
			t.Errorf("%q %+v: %v %v", c.out, c.v, task.Reason, queued)
		}
	}
}

func TestUnreadableJudgeNeverPasses(t *testing.T) {
	v, err := Judge(context.Background(), kit.NewFake().Default(kit.Say("fine!")), "x")
	if err != nil || v.Unreadable != Samples {
		t.Fatal(v, err)
	}
}

func TestEstimateWeighsBySamplingRate(t *testing.T) {
	got := EstimateDefects([]domain.Record{{Defect: true, Prob: 1}, {Defect: true, Prob: 0.1}, {Prob: 0.1}})
	if math.Abs(got-11) > 1e-9 {
		t.Fatal(got)
	}
}
