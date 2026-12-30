// Package service groups reviewer notes into categories and ranks them.
package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"prototypes/agent-patterns/evals/error-analysis/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Other collects notes that fit no category. If it grows, extend the taxonomy.
const Other = "other"

// Code assigns one note to a category. The model may only pick from the list:
// anything else it says becomes Other, so it cannot invent categories silently.
func Code(ctx context.Context, m kit.Model, tax []domain.Category, note string) (string, error) {
	var sys strings.Builder
	sys.WriteString("Reply with one category name for the reviewer note, or other.\n")
	for _, c := range tax {
		fmt.Fprintf(&sys, "- %s: %s\n", c.Name, c.Meaning)
	}
	out, err := kit.Ask(ctx, m, "coder", sys.String(), note)
	if err != nil {
		return "", err
	}
	out = strings.ToLower(strings.TrimSpace(out))
	for _, c := range tax {
		if out == c.Name {
			return out, nil
		}
	}
	return Other, nil
}

// Row is one line of the failure table.
type Row struct {
	Category string
	Count    int
	MaxSev   int
	Risk     int // sum of severities: frequency weighted by harm
	Examples []int
}

// Analyse codes every failing trace and sorts categories by risk.
func Analyse(ctx context.Context, m kit.Model, tax []domain.Category, traces []domain.Trace) ([]Row, error) {
	rows := map[string]*Row{}
	for _, t := range traces {
		if t.Note == "" {
			continue
		}
		c, err := Code(ctx, m, tax, t.Note)
		if err != nil {
			return nil, err
		}
		r := rows[c]
		if r == nil {
			r = &Row{Category: c}
			rows[c] = r
		}
		r.Count++
		r.Risk += t.Severity
		r.MaxSev = max(r.MaxSev, t.Severity)
		r.Examples = append(r.Examples, t.ID)
	}
	var out []Row
	for _, r := range rows {
		out = append(out, *r)
	}
	slices.SortFunc(out, func(a, b Row) int {
		if a.Risk != b.Risk {
			return b.Risk - a.Risk
		}
		return strings.Compare(a.Category, b.Category)
	})
	return out, nil
}

// Discovery counts, batch by batch, how many categories appear for the first
// time. Several zeros in a row suggest (but do not prove) that reading more
// traces will not add much: "saturation".
func Discovery(rows []Row, total, batch int) []int {
	if batch <= 0 {
		return nil
	}
	out := make([]int, (total+batch-1)/batch)
	for _, r := range rows {
		if len(r.Examples) > 0 {
			if i := (r.Examples[0] - 1) / batch; i >= 0 && i < len(out) {
				out[i]++
			}
		}
	}
	return out
}
