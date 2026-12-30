// Package service is the manager: announce, collect bids, award, verify,
// re-award on failure.
package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/contract-net/internal/domain"
	"prototypes/agent-patterns/multi-agent/contract-net/internal/repository"
	"prototypes/agent-patterns/multi-agent/internal/agent"
)

// ErrNoContractor means no usable bid led to a passing result.
var ErrNoContractor = errors.New("no contractor could do the task")

var bidSchema = kit.Object(map[string]kit.Schema{
	"accept": kit.Boolean(""), "cost": kit.Integer("1 to 1000"), "confidence": kit.Number("0 to 1"),
}, "accept", "cost", "confidence")

// Manager allocates tasks.
type Manager struct {
	Model     kit.Model
	Directory repository.Directory
	Trace     *kit.Trace
}

// Award runs one task and returns the result and who produced it.
func (m Manager) Award(ctx context.Context, t domain.Task) (string, string, error) {
	contractors := m.Directory.All()
	bids, err := m.collect(ctx, t, contractors)
	if err != nil {
		return "", "", err
	}
	score := map[string]float64{}
	system := map[string]string{}
	for _, c := range contractors {
		system[c.Name] = c.System
		score[c.Name] = c.Reliability()
	}
	for _, b := range bids {
		// Self-reported confidence is weighted by what actually happened before.
		score[b.Contractor] *= b.Confidence / float64(b.Cost)
		m.Trace.Log(b.Contractor, "bid", "cost=%d confidence=%.2f score=%.4f", b.Cost, b.Confidence, score[b.Contractor])
	}
	slices.SortStableFunc(bids, func(a, b domain.Bid) int { return cmp.Compare(score[b.Contractor], score[a.Contractor]) })
	for _, b := range bids {
		m.Trace.Log("manager", "award", "%s to %s", t.ID, b.Contractor)
		out, err := agent.Run(ctx, m.Model, agent.Agent{Name: b.Contractor, System: system[b.Contractor]}, "You won the contract. Do it: "+t.Description)
		if errors.Is(err, kit.ErrBudget) || ctx.Err() != nil {
			return "", "", err
		}
		if err == nil {
			err = t.Check(out)
		}
		m.Directory.Record(b.Contractor, err == nil)
		if err == nil {
			return out, b.Contractor, nil
		}
		m.Trace.Log("manager", "failed", "%s: %v", b.Contractor, err)
	}
	return "", "", fmt.Errorf("%w: %s", ErrNoContractor, t.ID)
}

// collect asks everyone at once. A bad bid disqualifies only its sender.
func (m Manager) collect(ctx context.Context, t domain.Task, cs []domain.Contractor) ([]domain.Bid, error) {
	bids := make([]domain.Bid, len(cs))
	errs := make([]error, len(cs))
	var wg sync.WaitGroup
	for i, c := range cs {
		wg.Go(func() {
			system := c.System + ` Bid on the task. Reply with JSON only: {"accept":true,"cost":1-1000,"confidence":0-1}`
			text, err := agent.Run(ctx, m.Model, agent.Agent{Name: c.Name, System: system}, "Task announcement: "+t.Description)
			if err == nil {
				bids[i], err = agent.Decode[domain.Bid](text, bidSchema)
			}
			if b := bids[i]; err == nil && (b.Cost < 1 || b.Cost > 1000 || b.Confidence < 0 || b.Confidence > 1) {
				err = errors.New("bid out of range")
			}
			bids[i].Contractor, errs[i] = c.Name, err
		})
	}
	wg.Wait()
	var ok []domain.Bid
	for i, b := range bids {
		switch {
		case errors.Is(errs[i], kit.ErrBudget) || ctx.Err() != nil:
			return nil, errs[i]
		case errs[i] != nil:
			m.Trace.Log(cs[i].Name, "no bid", "%v", errs[i])
		case b.Accept:
			ok = append(ok, b)
		}
	}
	return ok, nil
}
