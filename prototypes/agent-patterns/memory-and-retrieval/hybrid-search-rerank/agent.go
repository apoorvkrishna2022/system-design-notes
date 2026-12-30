package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

// rerank asks the model to reorder a short candidate list. It may only reorder:
// unknown ids are ignored and forgotten candidates keep their old order.
func rerank(ctx context.Context, m kit.Model, q string, cands []search.Hit) ([]search.Hit, int, error) {
	reply, err := kit.Ask(ctx, m, "reranker", `Order the passages best first. Reply {"ranking":["id",...]}.`,
		"Question: "+q+"\nContext:\n"+search.Format(cands))
	if err != nil {
		return nil, 0, err
	}
	var out struct {
		Ranking []string `json:"ranking"`
	}
	if json.Unmarshal([]byte(reply), &out) != nil {
		return cands, 0, nil // unreadable: keep the fused order
	}
	rest := slices.Clone(cands)
	var ordered []search.Hit
	unknown := 0
	for _, id := range out.Ranking {
		i := slices.IndexFunc(rest, func(h search.Hit) bool { return h.Doc.ID == id })
		if i < 0 {
			unknown++
			continue
		}
		ordered = append(ordered, rest[i])
		rest = slices.Delete(rest, i, i+1)
	}
	return append(ordered, rest...), unknown, nil
}

// labelled is a tiny golden set: query -> the one right document.
var labelled = []struct{ q, want string }{
	{"ERR-4012", "kb-err4012"},
	{"reimbursement timing", "kb-refund"},
	{"loud rattle", "kb-noise"},
	{"battery guarantee months", "kb-warranty"},
	{"battery charge time before first use", "kb-charge"},
	{"how long is the battery pack covered", "kb-warranty"},
}

var stages = []string{"bm25", "vector", "hybrid", "rerank"}

// Report counts, per stage, the queries whose top hit was right.
type Report struct {
	Top1    map[string]int
	Unknown int // ids the reranker made up
}

func run(ctx context.Context, w io.Writer, model kit.Model) (Report, error) {
	r := Report{Top1: map[string]int{}}
	budget := kit.NewBudget(kit.Limits{MaxCalls: len(labelled)})
	m := kit.Limit(model, budget) // the table below is the trace
	docs := corpus.Handbook().All()
	bm25, vector := search.NewBM25(docs), search.NewVector(docs)

	for _, c := range labelled {
		results := map[string][]search.Hit{"bm25": bm25.Search(c.q, 5), "vector": vector.Search(c.q, 5)}
		results["hybrid"] = search.RRF(5, results["bm25"], results["vector"])
		ranked, unknown, err := rerank(ctx, m, c.q, results["hybrid"])
		if err != nil {
			return r, err
		}
		results["rerank"], r.Unknown = ranked, r.Unknown+unknown
		fmt.Fprintf(w, "\n%q (want %s)\n", c.q, c.want)
		for _, s := range stages {
			ids := search.IDs(results[s])
			if len(ids) > 0 && ids[0] == c.want {
				r.Top1[s]++
			}
			fmt.Fprintf(w, "  %-7s %s\n", s, strings.Join(ids[:min(3, len(ids))], " "))
		}
	}
	fmt.Fprintln(w, "\ntop-1 correct (computed on this run):")
	for _, s := range stages {
		fmt.Fprintf(w, "  %-7s %d/%d\n", s, r.Top1[s], len(labelled))
	}
	fmt.Fprintf(w, "made-up ids ignored: %d\ncost: %s\n", r.Unknown, budget)
	return r, nil
}
