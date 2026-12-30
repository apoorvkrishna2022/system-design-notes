package service_test

import (
	"context"
	"errors"
	"math"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/rag-metrics/internal/demo"
	"prototypes/agent-patterns/evals/rag-metrics/internal/domain"
	"prototypes/agent-patterns/evals/rag-metrics/internal/retrieval"
	"prototypes/agent-patterns/evals/rag-metrics/internal/service"
)

func TestContextPrecisionRewardsRank(t *testing.T) {
	for _, c := range []struct {
		got  []string
		want float64
	}{
		{[]string{"a", "x"}, 1},
		{[]string{"x", "a"}, 0.5},
		{[]string{"a", "x", "b"}, (1 + 2.0/3) / 2},
		{[]string{"x"}, 0},
		{nil, 0},
	} {
		if p := service.ContextPrecision(c.got, []string{"a", "b"}); math.Abs(p-c.want) > 1e-9 {
			t.Errorf("%v: got %v want %v", c.got, p, c.want)
		}
	}
}

func TestEndToEnd(t *testing.T) {
	ctx := context.Background()
	fake := demo.Script()
	run := func(r retrieval.Retriever, v service.Verifier) []domain.Scores {
		s, err := demo.Evaluator(fake, r, v).Run(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	naive := run(retrieval.Count{}, service.Lexical{Threshold: 0.7})
	judged := run(retrieval.BM25{}, service.Judge{Model: fake})
	if naive[0].Faithfulness != 1 {
		t.Errorf("word overlap should be fooled by the wrong number: %v", naive[0].Faithfulness)
	}
	if judged[0].Faithfulness != 0.5 {
		t.Errorf("judge faithfulness = %v", judged[0].Faithfulness)
	}
	if judged[1].ContextPrecision <= naive[1].ContextPrecision {
		t.Errorf("BM25 precision %v should beat keyword count %v", judged[1].ContextPrecision, naive[1].ContextPrecision)
	}
	if judged[2].Faithfulness != 1 || judged[2].ContextRecall != 0 {
		t.Errorf("stale chunk: faithful %v recall %v", judged[2].Faithfulness, judged[2].ContextRecall)
	}
}

func TestJudgeRejectsWrongShape(t *testing.T) {
	fake := kit.NewFake(kit.Say(`{"supported":[true]}`), kit.Say(`{"supported":"yes"}`))
	_, err := service.Judge{Model: fake}.Verify(context.Background(), []string{"a", "b"}, nil)
	if !errors.Is(err, service.ErrBadVerdict) {
		t.Fatalf("got %v", err)
	}
}

func TestJudgeDoesNotActOnRefusal(t *testing.T) {
	fake := kit.NewFake(kit.StopWith(kit.StopRefusal, `{"supported":[true]}`))
	if _, err := (service.Judge{Model: fake}).Verify(context.Background(), []string{"a"}, nil); !errors.Is(err, kit.ErrRefusal) {
		t.Fatalf("got %v", err)
	}
}
