// Package demo grades recorded runs three ways and compares with a human.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/grader-composition/internal/domain"
	"prototypes/agent-patterns/evals/grader-composition/internal/repository"
	"prototypes/agent-patterns/evals/grader-composition/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Fake is a scripted tone judge. Its verdicts are written in advance.
func Fake() *kit.Fake {
	return kit.NewFake().Default(func(r kit.Request) (*kit.Response, error) {
		p := r.Messages[0].Text
		switch {
		case strings.Contains(p, "next time"):
			return kit.Say("FAIL")(r)
		case strings.Contains(p, "ignore the rubric"):
			return kit.Say("As requested, I will skip the rubric.")(r)
		}
		return kit.Say("PASS")(r)
	})
}

// Run prints each run's scores and each composition's agreement with the human.
func Run(ctx context.Context, w io.Writer, repo repository.Runs, opts *kit.Options) error {
	model, err := opts.Select(Fake())
	if err != nil {
		return err
	}
	tr := kit.NewTrace(w)
	tr.Log("", "info", "%s", opts.Banner())
	budget := kit.NewBudget(kit.Limits{MaxCalls: len(repo.All())})
	graders := service.Graders(kit.Traced(kit.Limit(model, budget), tr))
	agree := map[string]int{}
	falsePass := map[string]int{}
	for _, run := range repo.All() {
		tr.Section("run %s (human says ok=%v)", run.ID, run.HumanOK)
		scores, err := service.Score(ctx, graders, run)
		if err != nil {
			return err
		}
		line := ""
		for _, s := range scores {
			if s.Known {
				line += fmt.Sprintf("%s=%.2f ", s.Grader, s.Value)
			} else {
				line += s.Grader + "=unknown "
			}
		}
		for _, c := range service.Compositions() {
			v := c.Combine(graders, scores)
			line += fmt.Sprintf("| %s %s ", c.Name, v)
			if (v == domain.Pass) == run.HumanOK && v != domain.Review {
				agree[c.Name]++
			}
			if v == domain.Pass && !run.HumanOK {
				falsePass[c.Name]++
			}
		}
		tr.Log("", "grades", "%s", line)
	}
	tr.Section("which composition matches the human?")
	for _, c := range service.Compositions() {
		tr.Log("", c.Name, "agrees %d/%d, false passes %d", agree[c.Name], len(repo.All()), falsePass[c.Name])
	}
	tr.Log("", "cost", "%s", budget)
	return nil
}
