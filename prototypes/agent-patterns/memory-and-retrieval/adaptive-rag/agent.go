package main

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

// Route is how much retrieval a question deserves.
type Route string

const (
	None   Route = "none"
	Single Route = "single"
	Multi  Route = "multi"
)

const maxHops = 3

// Answer records the route taken and what it cost.
type Answer struct {
	Route, Final Route // chosen, and actually needed
	Text         string
	Calls        int
}

func ask(ctx context.Context, m kit.Model, index search.Searcher, q string) (Answer, error) {
	label, err := kit.Ask(ctx, m, "router", "Classify the question: none, single or multi. Reply with that one word.", "Question: "+q)
	if err != nil {
		return Answer{}, err
	}
	a := Answer{Route: Route(strings.TrimSpace(label))}
	if !slices.Contains([]Route{None, Single, Multi}, a.Route) {
		a.Route = Single // unreadable label: take the middle road
	}
	a.Final = a.Route
	if a.Route == None {
		a.Text, err = kit.Ask(ctx, m, "direct", "Answer briefly.", "Question: "+q)
		return a, err
	}

	hops := 1
	if a.Route == Multi {
		hops = maxHops
	}
	var found []search.Hit
	query := q
	for hop := 0; hop < hops; hop++ {
		for _, h := range index.Search(query, 2) {
			if !slices.ContainsFunc(found, func(f search.Hit) bool { return f.Doc.ID == h.Doc.ID }) {
				found = append(found, h)
			}
		}
		reply, err := kit.Ask(ctx, m, "hop", "Reply 'ANSWER: ...' if the context is enough, else 'SEARCH: keywords'.",
			"Question: "+q+"\nContext:\n"+search.Format(found))
		if err != nil {
			return a, err
		}
		if text, ok := strings.CutPrefix(reply, "ANSWER: "); ok {
			a.Text = text
			return a, nil
		}
		next, ok := strings.CutPrefix(reply, "SEARCH: ")
		if !ok {
			break
		}
		query = next
		if a.Final == Single { // the router was too optimistic: escalate
			a.Final, hops = Multi, maxHops
		}
	}
	a.Text = script.NotFound
	return a, nil
}

var questions = []string{
	"What is 6 times 7?",
	"Which battery pack does the Dusty Max use?",
	"Is the Dusty Mini safe to use?", // looks simple, needs two hops
}

func run(ctx context.Context, w io.Writer, model kit.Model) ([]Answer, error) {
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 16})
	m := kit.Traced(kit.Limit(model, budget), tr)
	index := search.NewBM25(corpus.Catalog().All())
	var out []Answer
	for _, q := range questions {
		tr.Section("%s", q)
		before, _ := budget.Used()
		a, err := ask(ctx, m, index, q)
		if err != nil {
			return out, err
		}
		after, _ := budget.Used()
		a.Calls = after - before
		tr.Log("", "answer", "%s (route %s -> %s, %d calls)", a.Text, a.Route, a.Final, a.Calls)
		out = append(out, a)
	}
	fmt.Fprintln(w, "\ncost:", budget)
	return out, nil
}
