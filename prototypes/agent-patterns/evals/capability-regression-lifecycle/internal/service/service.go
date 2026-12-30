// Package service runs one release against the suite and moves tasks along.
package service

import (
	"context"
	"strings"

	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/domain"
	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Policy sets the lifecycle rules.
type Policy struct {
	Trials     int     // attempts per task
	Graduate   int     // releases in a row with every trial passing
	SuspectAt  int     // releases with no pass at all before the task is suspected
	Saturation float64 // share of capability tasks fully passing that means "add harder ones"
}

// DefaultPolicy is used by the demo.
var DefaultPolicy = Policy{Trials: 3, Graduate: 2, SuspectAt: 3, Saturation: 0.75}

// Evaluate runs every task Trials times, decides the gate and updates the suite.
// A blocked release does not advance streaks or graduate anything.
func Evaluate(ctx context.Context, m kit.Model, repo repository.Suites, name string, p Policy) (domain.Release, error) {
	rel := domain.Release{Name: name}
	tasks, err := repo.Load()
	if err != nil {
		return rel, err
	}
	capTotal, capFull := 0, 0
	for _, t := range tasks {
		res := domain.Result{ID: t.ID, Suite: t.Suite, Trials: p.Trials}
		for range p.Trials {
			out, err := kit.Ask(ctx, m, "subject", "Answer with the result only.", t.Prompt)
			if err != nil {
				return rel, err
			}
			if strings.TrimSpace(out) == t.Want {
				res.Passed++
			}
		}
		full := res.Passed == p.Trials
		if t.Suite == domain.Regression && !full {
			rel.Blocked = append(rel.Blocked, t.ID)
		}
		if t.Suite == domain.Capability {
			capTotal++
			if full {
				capFull++
			}
		}
		rel.Results = append(rel.Results, res)
	}
	for i := range tasks {
		t, res := &tasks[i], rel.Results[i]
		t.Ever = t.Ever || res.Passed > 0
		t.Runs++
		if !t.Ever && t.Runs >= p.SuspectAt {
			rel.Suspect = append(rel.Suspect, t.ID)
		}
		if len(rel.Blocked) > 0 {
			continue
		}
		if res.Passed == res.Trials {
			t.Streak++
		} else {
			t.Streak = 0
		}
		if t.Suite == domain.Capability && t.Streak >= p.Graduate {
			t.Suite = domain.Regression
			rel.Graduated = append(rel.Graduated, t.ID)
		}
	}
	// Suspected broken tasks are excluded: nobody can saturate them.
	if solvable := capTotal - len(rel.Suspect); solvable > 0 {
		rel.Saturated = float64(capFull)/float64(solvable) >= p.Saturation
	}
	return rel, repo.Save(tasks)
}

// Overall is the naive single number: the share of all trials that passed.
func Overall(r domain.Release) float64 {
	var pass, all int
	for _, x := range r.Results {
		pass, all = pass+x.Passed, all+x.Trials
	}
	if all == 0 {
		return 0
	}
	return float64(pass) / float64(all)
}
