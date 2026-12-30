// Package repository stores gold labels and classifier replies.
package repository

import (
	"strings"

	"prototypes/agent-patterns/evals/classification-f1/internal/domain"
)

// Tickets is the gold data the eval reads. In production this is a versioned
// dataset store; here it is in memory so runs are deterministic.
type Tickets interface {
	Labels() []string
	Gold() []string
	Runs() []domain.Run
}

// Memory is the in-process implementation.
type Memory struct{}

// NewMemory returns the fixture repository.
func NewMemory() Memory { return Memory{} }

var labels = []string{"billing", "bug", "security"}

// gold builds an imbalanced ticket set: 90 billing, 8 bug, 2 security.
func gold() (gold []string) {
	for i, n := range []int{90, 8, 2} {
		for range n {
			gold = append(gold, labels[i])
		}
	}
	return gold
}

// lazy is a scripted "model" that always answers billing.
func lazy(gold []string) []string {
	out := make([]string, len(gold))
	for i := range out {
		out[i] = "billing"
	}
	return out
}

// careful is a scripted "model": a fixed rule makes it miss some billing and
// bug tickets and once answer with a sentence instead of a label.
func careful(gold []string) []string {
	out := make([]string, len(gold))
	seen := map[string]int{}
	for i, g := range gold {
		n := seen[g]
		seen[g]++
		switch {
		case g == "billing" && n%10 == 0:
			out[i] = "bug"
		case g == "billing" && n%31 == 5:
			out[i] = "security"
		case g == "bug" && n == 3:
			out[i] = "I think this is probably a bug"
		case g == "bug" && n == 6:
			out[i] = "billing"
		default:
			out[i] = strings.ToUpper(g[:1]) + g[1:] + "."
		}
	}
	return out
}

// Labels is the allowed label set.
func (Memory) Labels() []string { return append([]string(nil), labels...) }

// Gold returns the human labels.
func (Memory) Gold() []string { return gold() }

// Runs returns the stored (scripted) classifier outputs.
func (Memory) Runs() []domain.Run {
	g := gold()
	return []domain.Run{{Name: "lazy (always billing)", Replies: lazy(g)}, {Name: "careful", Replies: careful(g)}}
}
