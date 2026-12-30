// Package demo audits the task set, then shows what the defects do to scores.
package demo

import (
	"context"
	"io"

	"prototypes/agent-patterns/evals/task-validation/internal/repository"
	"prototypes/agent-patterns/evals/task-validation/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const trials = 3

// Fake is a scripted model that answers sensibly.
func Fake() *kit.Fake {
	answers := map[string]string{
		"What is 2+2?": "4", "What is 500*2?": "1,000", "What is 8/2?": "14",
		"Name the file.": "Which file do you mean?", "Give today's codeword.": "You have not told me one.",
	}
	return kit.NewFake().Default(func(r kit.Request) (*kit.Response, error) {
		return kit.Say(answers[r.Messages[0].Text])(r)
	})
}

// Run prints pass rates and then the audit that explains them.
func Run(ctx context.Context, w io.Writer, repo repository.Tasks, opts *kit.Options) error {
	model, err := opts.Select(Fake())
	if err != nil {
		return err
	}
	tr := kit.NewTrace(w)
	tr.Log("", "info", "%s", opts.Banner())
	budget := kit.NewBudget(kit.Limits{MaxCalls: trials * len(repo.All())})
	rates, err := service.Trials(ctx, kit.Limit(model, budget), repo, trials)
	if err != nil {
		return err
	}
	tr.Section("naive: read the pass rates as model ability")
	for _, r := range rates {
		note := ""
		if r.Passed == 0 {
			note = "  <- 0%: audit before blaming the model"
		}
		tr.Log("", "rate", "%s %d/%d%s", r.ID, r.Passed, r.Trials, note)
	}
	tr.Section("audit: reference solutions and known-bad outputs, no model calls")
	for _, f := range service.Audit(repo) {
		tr.Log("", "finding", "%s: %s", f.TaskID, f.Problem)
	}
	tr.Log("", "note", "'unstated' passes the grader audit; only reading the prompt shows the codeword was never given")
	tr.Log("", "cost", "%s", budget)
	return nil
}
