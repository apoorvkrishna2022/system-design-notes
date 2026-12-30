// Package domain holds judged queries and ranked runs.
package domain

// Judgments maps document id to graded relevance (0 = not relevant).
type Judgments map[string]int

// Query is one judged query.
type Query struct {
	Text   string
	Judged Judgments
}

// System is one retriever's ranked ids, Runs[i] answering query i.
type System struct {
	Name string
	Runs [][]string
}
