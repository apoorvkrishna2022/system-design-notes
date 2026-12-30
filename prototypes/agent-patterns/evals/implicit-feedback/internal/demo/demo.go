// Package demo compares two variants by different signals.
package demo

import (
	"fmt"
	"io"
	"maps"
	"slices"

	"prototypes/agent-patterns/evals/implicit-feedback/internal/repository"
	"prototypes/agent-patterns/evals/implicit-feedback/internal/service"
)

func pct(a, b int) string {
	if b == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.0f%% (%d/%d)", 100*float64(a)/float64(b), a, b)
}

// Run executes the demo. It makes no model calls: this is log analysis.
func Run(w io.Writer, repo repository.Sessions) {
	all := repo.All()
	fmt.Fprintln(w, "no model is used: the input is a synthetic event log")
	fmt.Fprintf(w, "\n%-28s %-14s %-14s\n", "signal", "A", "B")
	a, b := service.Aggregate(all, "A"), service.Aggregate(all, "B")
	row := func(n, x, y string) { fmt.Fprintf(w, "%-28s %-14s %-14s\n", n, x, y) }
	row("thumbs up among thumbed", pct(a.ThumbsUp, a.Thumbed), pct(b.ThumbsUp, b.Thumbed))
	row("sessions with any thumb", pct(a.Thumbed, a.N), pct(b.Thumbed, b.N))
	row("acceptance rate", pct(a.Accepted, a.N), pct(b.Accepted, b.N))
	kept := func(s service.Signals) string {
		if s.Accepted == 0 {
			return "n/a"
		}
		return fmt.Sprintf("%.0f%%", 100*s.KeptSum/float64(s.Accepted))
	}
	row("text kept after accept", kept(a), kept(b))
	row("regenerated", pct(a.Regenerated, a.N), pct(b.Regenerated, b.N))
	row("asked again", pct(a.Rephrased, a.N), pct(b.Rephrased, b.N))
	row("success (strict)", pct(a.Succeeded, a.N), pct(b.Succeeded, b.N))
	fmt.Fprintln(w, "\nthumbs and acceptance favour B (naive); kept text and repeat questions favour A")
	fmt.Fprintln(w, "\nreview queue (candidates for the golden set, a person confirms each):")
	seen := map[string]int{}
	for _, s := range all {
		if why := service.Failed(s); why != "" {
			seen[s.Variant+": "+why]++
		}
	}
	for _, k := range slices.Sorted(maps.Keys(seen)) {
		fmt.Fprintf(w, "  %-36s %d sessions\n", k, seen[k])
	}
}
