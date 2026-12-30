package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

// Critique mirrors Self-RAG's reflection tokens: ISREL, ISSUP, ISUSE.
type Critique struct {
	Relevant bool   `json:"relevant"`
	Support  string `json:"support"` // full, partial or none
	Useful   int    `json:"useful"`  // 1-5
}

var critiqueSchema = kit.Object(map[string]kit.Schema{
	"relevant": kit.Boolean("passage is on topic"),
	"support":  kit.Enum("answer backed by passage", "full", "partial", "none"),
	"useful":   kit.Integer("1-5"),
}, "relevant", "support", "useful")

func critique(ctx context.Context, m kit.Model, q, passage, answer string) (Critique, error) {
	text, err := kit.Ask(ctx, m, "critic", "Judge the answer. Reply only with JSON {relevant, support, useful}.",
		"Question: "+q+"\nPassage: "+passage+"\nAnswer: "+answer)
	if err != nil {
		return Critique{}, err
	}
	bad := Critique{Support: "none", Useful: 1} // fail closed
	var c Critique
	if critiqueSchema.Validate([]byte(text)) != nil || json.Unmarshal([]byte(text), &c) != nil {
		return bad, nil
	}
	c.Useful = max(1, min(5, c.Useful))
	return c, nil
}

func (c Critique) score() int {
	if !c.Relevant || c.Support == "none" {
		return 0
	}
	s := c.Useful
	if c.Support == "full" {
		s += 10
	}
	return s
}

// Answer is the selected candidate.
type Answer struct {
	Retrieved bool
	Text      string
	Support   string
	Revised   bool
}

func ask(ctx context.Context, m kit.Model, index search.Searcher, q string) (Answer, error) {
	need, err := kit.Ask(ctx, m, "decider", "Would looking up documents help? Reply yes or no.", "Question: "+q)
	if err != nil {
		return Answer{}, err
	}
	if need == "no" {
		text, err := kit.Ask(ctx, m, "writer", "Answer briefly.", "Question: "+q)
		return Answer{Text: text}, err
	}
	best, bestScore := Answer{Retrieved: true, Text: script.NotFound, Support: "none"}, 0
	// One candidate per passage, each judged against its own passage.
	for _, h := range index.Search(q, 3) {
		prompt := "Question: " + q + "\nContext:\n" + search.Format([]search.Hit{h})
		revised := false
		for range 2 { // at most one revision
			text, err := kit.Ask(ctx, m, "writer", "Answer only from the context.", prompt)
			if err != nil {
				return best, err
			}
			c, err := critique(ctx, m, q, h.Doc.Text, text)
			if err != nil {
				return best, err
			}
			if c.score() > bestScore {
				best, bestScore = Answer{Retrieved: true, Text: text, Support: c.Support, Revised: revised}, c.score()
			}
			if !c.Relevant || c.Support != "partial" {
				break
			}
			prompt += "Feedback: remove every claim the passage does not state.\n"
			revised = true
		}
		if bestScore >= 15 { // fully supported and very useful: stop paying
			break
		}
	}
	return best, nil
}

var questions = []string{
	"What is 6 times 7?",
	"How long does the warranty cover the drive motor?",
	"Who is the company's chief executive?",
}

func run(ctx context.Context, w io.Writer, model kit.Model) ([]Answer, error) {
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 24})
	m := kit.Traced(kit.Limit(model, budget), tr)
	index := search.NewBM25(corpus.Handbook().All())
	var out []Answer
	for _, q := range questions {
		tr.Section("%s", q)
		a, err := ask(ctx, m, index, q)
		if err != nil {
			return out, err
		}
		tr.Log("", "answer", "%s (retrieved=%t support=%q revised=%t)", a.Text, a.Retrieved, a.Support, a.Revised)
		out = append(out, a)
	}
	fmt.Fprintln(w, "\ncost:", budget)
	return out, nil
}
