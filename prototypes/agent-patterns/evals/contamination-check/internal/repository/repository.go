// Package repository stores the benchmark and the training documents.
package repository

import (
	"fmt"

	"prototypes/agent-patterns/evals/contamination-check/internal/domain"
)

// Benchmark gives the items, the corpus and the canary marker.
type Benchmark interface {
	Items() []domain.Item
	Corpus() domain.Corpus
	Canary() string
}

// Memory is the in-memory implementation.
type Memory struct{}

// NewMemory builds it.
func NewMemory() Memory { return Memory{} }

// Canary is a unique marker published with the benchmark: finding it in a
// corpus proves that the file was copied in. Absence proves nothing.
func (Memory) Canary() string { return "EVAL-CANARY-7f3a91c2-do-not-train" }

var numbers = [][2]int{{12, 7}, {23, 9}, {31, 4}, {45, 6}, {52, 3}, {64, 5}, {77, 8}, {86, 2}, {91, 7}, {18, 3}}

func question(a, b int) string {
	return fmt.Sprintf("A farmer packs %d boxes with %d apples each. How many apples are packed?", a, b)
}

// Items implements Benchmark.
func (Memory) Items() []domain.Item {
	var out []domain.Item
	for _, n := range numbers {
		a, b := n[0], n[1]
		out = append(out, domain.Item{
			Question: question(a, b), Answer: fmt.Sprint(a * b),
			VariantQuestion: question(a+2, b+1), VariantAnswer: fmt.Sprint((a + 2) * (b + 1)),
		})
	}
	return out
}

// Corpus holds verbatim copies of some items and a paraphrase of others.
func (m Memory) Corpus() domain.Corpus {
	c := domain.Corpus{"forum dump " + m.Canary()}
	for i, it := range m.Items() {
		switch {
		case i < 3:
			c = append(c, "solved: "+it.Question+" Answer "+it.Answer)
		case i < 7:
			c = append(c, fmt.Sprintf("Apples per box %d, boxes %d, total %s.", numbers[i][1], numbers[i][0], it.Answer))
		}
	}
	return c
}
