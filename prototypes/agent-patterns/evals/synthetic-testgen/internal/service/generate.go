package service

import (
	"context"
	"strings"

	"prototypes/agent-patterns/evals/synthetic-testgen/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func trigrams(s string) map[string]bool {
	r := []rune(strings.ToLower(strings.Join(strings.Fields(s), " ")))
	m := map[string]bool{}
	for i := 0; i+3 <= len(r); i++ {
		m[string(r[i:i+3])] = true
	}
	return m
}

// Similarity is the Jaccard index of the character trigrams of two strings.
func Similarity(a, b string) float64 {
	x, y := trigrams(a), trigrams(b)
	both := 0
	for k := range x {
		if y[k] {
			both++
		}
	}
	union := len(x) + len(y) - both
	if union == 0 {
		return 1
	}
	return float64(both) / float64(union)
}

// Accept rejects generated text that would make a bad test.
func Accept(query string, have []domain.Case) (ok bool, why string) {
	switch {
	case strings.TrimSpace(query) == "":
		return false, "empty"
	case len(query) > 200:
		return false, "too long to be a user message"
	}
	for _, c := range have {
		if Similarity(query, c.Query) > 0.8 {
			return false, "near duplicate of " + c.Tuple.String()
		}
	}
	return true, ""
}

// Generate turns each tuple into a query with one model call.
func Generate(ctx context.Context, m kit.Model, tuples []domain.Tuple) (kept []domain.Case, rejected []string, err error) {
	for _, t := range tuples {
		q, err := kit.Ask(ctx, m, "writer", "Write one support message a user with these traits would send. Message only.",
			strings.Join(t, " | "))
		if err != nil {
			return kept, rejected, err
		}
		if ok, why := Accept(q, kept); ok {
			kept = append(kept, domain.Case{Tuple: t, Query: q})
		} else {
			rejected = append(rejected, t.String()+": "+why)
		}
	}
	return kept, rejected, nil
}
