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

// Chunk is a piece cut from a longer manual. Alone, it may not say what it is
// about.
type Chunk struct{ ID, Manual, Section, Text string }

func chunks() []Chunk {
	return []Chunk{
		{"c1", "Dusty Mini manual", "Charging", "A full charge takes 2 hours and the light turns green."},
		{"c2", "Dusty Max manual", "Charging", "A full charge takes 5 hours and the light turns green."},
		{"c3", "Dusty Mini manual", "Care", "Rinse the filter monthly and let it dry."},
		{"c4", "Dusty Max manual", "Care", "Replace the filter every six months."},
	}
}

const maxContext = 200

// contextualize prepends a model-written line saying where the chunk belongs,
// BEFORE indexing. An empty or oversized line is replaced by the manual name.
func contextualize(ctx context.Context, m kit.Model, c Chunk) (string, error) {
	line, err := kit.Ask(ctx, m, "contextualizer", "Say in one short sentence where this chunk sits in its document.",
		fmt.Sprintf("Manual: %s\nSection: %s\nChunk: %s", c.Manual, c.Section, c.Text))
	if err != nil {
		return "", err
	}
	line = strings.TrimSpace(line)
	if line == "" || len(line) > maxContext {
		line = c.Manual + "."
	}
	return line, nil
}

// Result is the top hit for the same query on both indexes.
type Result struct{ Plain, Contextual string }

func run(ctx context.Context, w io.Writer, model kit.Model) (Result, error) {
	var r Result
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 8})
	m := kit.Traced(kit.Limit(model, budget), tr)

	var plain, rich []corpus.Doc
	tr.Section("indexing")
	for _, c := range chunks() {
		line, err := contextualize(ctx, m, c)
		if err != nil {
			return r, err
		}
		plain = append(plain, corpus.Doc{ID: c.ID, Text: c.Text})
		rich = append(rich, corpus.Doc{ID: c.ID, Text: line + " " + c.Text})
	}
	const q = "how long is a Dusty Max charge"
	tr.Section("%s", q)
	for _, x := range []struct {
		name string
		docs []corpus.Doc
		top  *string
	}{{"plain", plain, &r.Plain}, {"context", rich, &r.Contextual}} {
		hits := search.NewBM25(x.docs).Search(q, 2)
		*x.top = hits[0].Doc.ID
		for _, h := range hits {
			tr.Log("", x.name, "%.2f %s %s", h.Score, h.Doc.ID, h.Doc.Text)
		}
	}
	fmt.Fprintln(w, "\ncost:", budget)
	return r, nil
}
