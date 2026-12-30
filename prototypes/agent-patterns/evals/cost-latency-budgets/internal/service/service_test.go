package service

import (
	"testing"
	"time"

	"prototypes/agent-patterns/evals/cost-latency-budgets/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestPercentile(t *testing.T) {
	v := []time.Duration{5, 1, 4, 2, 3}
	if Percentile(v, 50) != 3 || Percentile(v, 95) != 5 || Percentile(v, 0) != 1 || Percentile(nil, 50) != 0 {
		t.Fatal(Percentile(v, 50), Percentile(v, 95))
	}
	if v[0] != 5 {
		t.Fatal("input reordered")
	}
}

func TestP95CatchesWhatMeanHides(t *testing.T) {
	var rows []domain.Sample
	for i := range 20 {
		d := 100 * time.Millisecond
		if i >= 18 {
			d = 5 * time.Second
		}
		rows = append(rows, domain.Sample{Correct: true, Latency: d})
	}
	r := Judge("c", rows, domain.Budget{MaxP95: time.Second, MaxMeanCost: 1})
	if r.Mean >= time.Second || len(r.Violations) != 1 || r.Violations[0] != "p95 latency" {
		t.Fatalf("%+v", r)
	}
}

func TestCost(t *testing.T) {
	got := Cost(kit.Usage{InputTokens: 1e6, OutputTokens: 5e5}, domain.Price{Input: 8, Output: 40})
	if got != 28 {
		t.Fatal(got)
	}
	if len(Judge("x", nil, domain.Budget{}).Violations) == 0 {
		t.Fatal("no data must not pass")
	}
}
