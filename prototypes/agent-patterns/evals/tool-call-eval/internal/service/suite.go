package service

import (
	"context"
	"fmt"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/tool-call-eval/internal/domain"
	"prototypes/agent-patterns/evals/tool-call-eval/internal/repository"
)

// Result is one case graded by every grader.
type Result struct {
	Case     domain.Case
	Calls    []kit.ToolCall
	Verdicts []domain.Verdict // same order as the graders
}

// Report is the whole run. Precision and recall count calls, not cases.
type Report struct {
	Results   []Result
	Precision float64 // matched calls / calls made
	Recall    float64 // matched calls / calls expected
}

// Run makes one model call per case and grades what comes back.
func Run(ctx context.Context, m kit.Model, repo repository.Cases, tools []kit.ToolDef, graders []Grader) (Report, error) {
	var r Report
	matched, made, expected := 0, 0, 0
	for _, c := range repo.Cases() {
		resp, err := m.Complete(ctx, kit.Request{Agent: "agent", System: "Use tools only when they are needed.",
			Messages: []kit.Message{kit.User(c.Prompt)}, Tools: tools})
		if err != nil {
			return r, fmt.Errorf("case %s: %w", c.ID, err)
		}
		res := Result{Case: c, Calls: resp.Message.ToolCalls}
		unsafe := resp.Err()
		for _, g := range graders {
			v := g.Grade(c, res.Calls)
			if unsafe != nil { // a truncated or refused reply never passes
				v = fail("%v", unsafe)
			}
			res.Verdicts = append(res.Verdicts, v)
		}
		if unsafe == nil {
			matched += Matched(c.Expected, res.Calls)
		}
		made += len(res.Calls)
		expected += len(c.Expected)
		r.Results = append(r.Results, res)
	}
	r.Precision, r.Recall = ratio(matched, made), ratio(matched, expected)
	return r, nil
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}
