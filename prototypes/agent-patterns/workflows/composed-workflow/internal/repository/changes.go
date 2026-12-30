// Package repository stores the labelled changes used to compare designs.
package repository

import "prototypes/agent-patterns/workflows/composed-workflow/internal/domain"

// Changes lists labelled changes.
type Changes interface{ All() []domain.Change }

type fixed []domain.Change

func (f fixed) All() []domain.Change { return f }

// Sample is deliberately tiny; a real comparison needs many more changes.
func Sample() Changes {
	return fixed{
		{ID: "docs", Diff: "- teh server\n+ the server"},
		{ID: "query", Diff: "+ q := \"SELECT * FROM u WHERE id=\" + id\n+ rows, _ := db.Query(q)", Bugs: []string{"sql-injection", "ignored-error"}},
		{ID: "loop", Diff: "+ for i := 0; i <= len(xs); i++ {\n+   sum += xs[i]", Bugs: []string{"off-by-one"}},
	}
}
