package main

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

// Result compares the three rankings for one query.
type Result struct {
	Direct, Hypothetical, Fused []string
}

// hyde searches with a made-up ANSWER, which is worded like the documents, in
// place of the question. The made-up text is used only as a search key: it is
// never shown to the user, because it may be false.
func hyde(ctx context.Context, m kit.Model, index search.Searcher, q string) (Result, error) {
	fake, err := kit.Ask(ctx, m, "writer", "Write a short passage that might answer the question, as a manual would.", "Question: "+q)
	if err != nil {
		return Result{}, err
	}
	direct, hypo := index.Search(q, 3), index.Search(fake, 3)
	return Result{
		Direct:       search.IDs(direct),
		Hypothetical: search.IDs(hypo),
		Fused:        search.IDs(search.RRF(3, direct, hypo)), // the safety net
	}, nil
}

var questions = []string{
	"My vacuum is making an awful racket",
	"Which Wi-Fi band does it need?", // the writer goes off topic here
}

func run(ctx context.Context, w io.Writer, model kit.Model) ([]Result, error) {
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 4})
	m := kit.Traced(kit.Limit(model, budget), tr)
	index := search.NewVector(corpus.Handbook().All())
	var out []Result
	for _, q := range questions {
		tr.Section("%s", q)
		r, err := hyde(ctx, m, index, q)
		if err != nil {
			return out, err
		}
		tr.Log("", "direct", "%v", r.Direct)
		tr.Log("", "hyde", "%v", r.Hypothetical)
		tr.Log("", "fused", "%v", r.Fused)
		out = append(out, r)
	}
	fmt.Fprintln(w, "\ncost:", budget)
	return out, nil
}
