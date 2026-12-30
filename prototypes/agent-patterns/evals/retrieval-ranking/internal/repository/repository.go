// Package repository stores relevance judgments and retriever output.
package repository

import (
	"prototypes/agent-patterns/evals/retrieval-ranking/internal/domain"
)

// Runs is the gold data the eval reads. In production this is a versioned
// dataset store; here it is in memory so runs are deterministic.
type Runs interface {
	Queries() []domain.Query
	Systems() []domain.System
}

// Memory is the in-process implementation.
type Memory struct{}

// NewMemory returns the fixture repository.
func NewMemory() Memory { return Memory{} }

// Judgments: 3 = answers the query, 2 = useful, 1 = marginal.
var queries = []domain.Query{
	{Text: "reset 2FA", Judged: domain.Judgments{"a": 3, "b": 2, "c": 2}},
	{Text: "export invoices", Judged: domain.Judgments{"d": 3, "e": 2, "f": 1}},
	{Text: "delete account", Judged: domain.Judgments{"g": 3, "h": 2}},
}

// Ranked lists are fixtures standing in for three retrievers.
var systems = []domain.System{
	{Name: "good order", Runs: [][]string{{"a", "b", "c", "x", "y"}, {"d", "e", "f", "x", "y"}, {"g", "h", "x", "y", "z"}}},
	{Name: "buried", Runs: [][]string{{"x", "y", "z", "w", "a"}, {"x", "y", "z", "w", "d"}, {"x", "y", "z", "w", "g"}}},
	{Name: "weaker hit first", Runs: [][]string{{"c", "x", "y", "z", "w"}, {"f", "x", "y", "z", "w"}, {"h", "x", "y", "z", "w"}}},
}

// Queries returns the judged queries.
func (Memory) Queries() []domain.Query { return queries }

// Systems returns the stored ranked lists.
func (Memory) Systems() []domain.System { return systems }
