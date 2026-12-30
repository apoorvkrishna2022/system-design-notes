// Package service measures configurations and judges them against a budget.
package service

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"prototypes/agent-patterns/evals/cost-latency-budgets/internal/domain"
	"prototypes/agent-patterns/evals/cost-latency-budgets/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Meter measures calls. Now is injected so the offline demo can use a virtual
// clock and stay deterministic.
type Meter struct {
	Model kit.Model
	Now   func() time.Time
	Price domain.Price
	Store repository.Samples
}

// Cost converts token usage to money.
func Cost(u kit.Usage, p domain.Price) float64 {
	return (float64(u.InputTokens)*p.Input + float64(u.OutputTokens)*p.Output) / 1e6
}

// Run measures every task under one configuration.
func (m Meter) Run(ctx context.Context, config, system string, tasks []domain.Task) error {
	for _, t := range tasks {
		start := m.Now()
		resp, err := m.Model.Complete(ctx, kit.Request{Agent: config, System: system, Messages: []kit.Message{kit.User(t.Prompt)}})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return fmt.Errorf("%s %s: %w", config, t.ID, err)
		}
		f := strings.Fields(resp.Message.Text)
		m.Store.Add(domain.Sample{
			Config: config, TaskID: t.ID,
			Correct: len(f) > 0 && strings.Trim(f[len(f)-1], ".") == t.Want,
			Tokens:  resp.Usage.Total(),
			CostUSD: Cost(resp.Usage, m.Price),
			Latency: m.Now().Sub(start),
		})
	}
	return nil
}

// Percentile uses the nearest-rank method: the smallest value with at least p%
// of the values at or below it.
func Percentile(values []time.Duration, p float64) time.Duration {
	if len(values) == 0 {
		return 0
	}
	s := slices.Clone(values)
	slices.Sort(s)
	rank := int(math.Ceil(p / 100 * float64(len(s))))
	return s[min(max(rank, 1), len(s))-1]
}

// Judge aggregates and lists every budget violation.
func Judge(config string, rows []domain.Sample, b domain.Budget) domain.Report {
	r := domain.Report{Config: config}
	if len(rows) == 0 {
		r.Violations = []string{"no samples"}
		return r
	}
	var lat []time.Duration
	for _, s := range rows {
		lat = append(lat, s.Latency)
		r.Mean += s.Latency / time.Duration(len(rows))
		r.MeanCost += s.CostUSD / float64(len(rows))
		if s.Correct {
			r.Accuracy += 1 / float64(len(rows))
		}
	}
	r.P50, r.P95 = Percentile(lat, 50), Percentile(lat, 95)
	if r.Accuracy < b.MinAccuracy-1e-9 {
		r.Violations = append(r.Violations, "accuracy")
	}
	if r.P95 > b.MaxP95 {
		r.Violations = append(r.Violations, "p95 latency")
	}
	if r.MeanCost > b.MaxMeanCost {
		r.Violations = append(r.Violations, "cost")
	}
	return r
}
