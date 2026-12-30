package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

const maxVariants = 4

// Result compares one-query retrieval with fused retrieval.
type Result struct {
	Variants      []string
	Single, Fused []string
}

// parseVariants bounds what the model can make us do: unique, non-empty, short,
// and at most maxVariants of them.
func parseVariants(q, reply string) []string {
	out := []string{q} // the user's own words always take part
	seen := map[string]bool{q: true}
	for line := range strings.SplitSeq(reply, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || len(line) > 200 || seen[line] {
			continue
		}
		seen[line] = true
		if out = append(out, line); len(out) > maxVariants {
			break
		}
	}
	return out
}

func fuse(ctx context.Context, m kit.Model, index search.Searcher, q string) (Result, error) {
	reply, err := kit.Ask(ctx, m, "rewriter", "Write up to 4 different search queries, one per line.", "Question: "+q)
	if err != nil {
		return Result{}, err
	}
	r := Result{Variants: parseVariants(q, reply), Single: search.IDs(index.Search(q, 3))}
	var lists [][]search.Hit
	for _, v := range r.Variants {
		lists = append(lists, index.Search(v, 3))
	}
	r.Fused = search.IDs(search.RRF(3, lists...))
	return r, nil
}

func run(ctx context.Context, w io.Writer, model kit.Model) (Result, error) {
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 2})
	m := kit.Traced(kit.Limit(model, budget), tr)
	index := search.NewBM25(corpus.Handbook().All())
	const q = "My robot stopped working, is it covered?"
	tr.Section("%s", q)
	r, err := fuse(ctx, m, index, q)
	if err != nil {
		return r, err
	}
	for _, v := range r.Variants {
		tr.Log("", "query", "%q -> %v", v, search.IDs(index.Search(v, 3)))
	}
	tr.Log("", "single", "%v", r.Single)
	tr.Log("", "fused", "%v", r.Fused)
	fmt.Fprintln(w, "\ncost:", budget)
	return r, nil
}
