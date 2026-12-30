package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

func documents() []corpus.Doc {
	d := func(id, text string) corpus.Doc { return corpus.Doc{ID: id, Text: text} }
	return []corpus.Doc{
		d("g1", "DustyMini uses PackBP2."),
		d("g2", "PackBP2 is-made-by Voltaro."),
		d("g3", "Voltaro is-based-in Pune."),
		d("g4", "DustyMini is-assembled-by LarkPlant."),
		d("g5", "AquaMop uses TankT1."),
		d("g6", "TankT1 is-made-by Plastiq."),
		d("g7", "AquaMop is-sold-by HomeMart."),
		d("g8", "Plastiq is-based-in Oslo."),
	}
}

const maxTriples = 20

// extract turns one document into triples. The model's output is checked: both
// entity names must literally occur in the document, so invented ones are lost.
func extract(ctx context.Context, m kit.Model, d corpus.Doc) (kept []Triple, dropped int, err error) {
	text, err := kit.Ask(ctx, m, "extractor", `Extract facts as a JSON list of {"subject","relation","object"}.`, "Document: "+d.Text)
	if err != nil {
		return nil, 0, err
	}
	var all []Triple
	if json.Unmarshal([]byte(text), &all) != nil {
		return nil, 1, nil // unreadable output costs this document, not the run
	}
	for i, t := range all {
		if i >= maxTriples || t.Subject == "" || t.Object == "" ||
			!strings.Contains(d.Text, t.Subject) || !strings.Contains(d.Text, t.Object) {
			dropped++
			continue
		}
		t.Source = d.ID
		kept = append(kept, t)
	}
	return kept, dropped, nil
}

func lines(ts []Triple) string {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(t.String() + "\n")
	}
	return b.String()
}

// local answers a question about one entity from its surroundings.
func local(ctx context.Context, m kit.Model, g GraphRepository, q string) (string, error) {
	for _, e := range g.Entities() {
		if strings.Contains(q, e) {
			return kit.Ask(ctx, m, "local", "Follow the facts to answer.", "Question: "+q+"\nFacts:\n"+lines(neighbourhood(g, e, 3)))
		}
	}
	return "no known entity in the question", nil
}

// global answers a question about the whole corpus by map-reduce over community
// summaries. Real GraphRAG builds the summaries once, at indexing time.
func global(ctx context.Context, m kit.Model, g GraphRepository, q string) (string, int, error) {
	var summaries []string
	for _, members := range communities(g) {
		var facts []Triple
		seen := map[Triple]bool{}
		for _, e := range members {
			for _, t := range g.EdgesOf(e) {
				if !seen[t] {
					seen[t] = true
					facts = append(facts, t)
				}
			}
		}
		s, err := kit.Ask(ctx, m, "summarizer", "Summarise this community.", "Members: "+strings.Join(members, ", ")+"\nFacts:\n"+lines(facts))
		if err != nil {
			return "", 0, err
		}
		summaries = append(summaries, s)
	}
	out, err := kit.Ask(ctx, m, "reducer", "Combine the summaries into one answer.", "Question: "+q+"\nSummaries:\n"+strings.Join(summaries, "\n"))
	return out, len(summaries), err
}

// Report holds what the demo computed.
type Report struct {
	Triples, Dropped, Communities int
	Baseline, Local, Global       string
}

func run(ctx context.Context, w io.Writer, model kit.Model) (Report, error) {
	var r Report
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 20})
	m := kit.Traced(kit.Limit(model, budget), tr)
	graph := newMemoryGraph()

	tr.Section("indexing: extract a graph")
	for _, d := range documents() {
		ts, dropped, err := extract(ctx, m, d)
		if err != nil {
			return r, err
		}
		r.Triples += len(ts)
		r.Dropped += dropped
		for _, t := range ts {
			graph.Add(t)
		}
	}
	tr.Log("", "graph", "%d triples kept, %d rejected", r.Triples, r.Dropped)

	const q = "In which city is the maker of the DustyMini battery based?"
	tr.Section("baseline: keyword top-2 on %q", q)
	r.Baseline = search.Format(search.NewBM25(documents()).Search(q, 2))
	tr.Log("", "found", "%s", r.Baseline)

	tr.Section("local search")
	var err error
	if r.Local, err = local(ctx, m, graph, "In which city is the maker of the DustyMini battery based?"); err != nil {
		return r, err
	}
	tr.Section("global search")
	if r.Global, r.Communities, err = global(ctx, m, graph, "What are the main product groups?"); err != nil {
		return r, err
	}
	tr.Log("", "answer", "%s", r.Global)
	fmt.Fprintln(w, "\ncost:", budget)
	return r, nil
}
