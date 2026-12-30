// Package service turns logged behaviour into quality signals.
package service

import "prototypes/agent-patterns/evals/implicit-feedback/internal/domain"

// Signals are per-variant rates.
type Signals struct {
	N                                 int
	Thumbed, ThumbsUp                 int
	Accepted                          int
	KeptSum                           float64
	Regenerated, Rephrased, Succeeded int
}

// Failed says why a session is worth a human look, or "".
func Failed(s domain.Session) string {
	switch {
	case s.Thumb < 0:
		return "thumbs down"
	case s.Next != "" && s.NextAfter <= 180 && Rephrase(s.Query, s.Next):
		return "asked again within 3 minutes"
	case s.Regenerated:
		return "regenerated"
	case s.Accepted && Kept(s.Answer, s.Final) < 0.5:
		return "accepted then rewritten"
	}
	return ""
}

// Aggregate computes signals for one variant. Success is strict: accepted,
// mostly kept and not asked again. Silent abandonment is not success.
func Aggregate(all []domain.Session, variant string) Signals {
	var g Signals
	for _, s := range all {
		if s.Variant != variant {
			continue
		}
		g.N++
		if s.Thumb != 0 {
			g.Thumbed++
			if s.Thumb > 0 {
				g.ThumbsUp++
			}
		}
		if s.Accepted {
			g.Accepted++
			g.KeptSum += Kept(s.Answer, s.Final)
		}
		if s.Regenerated {
			g.Regenerated++
		}
		if s.Next != "" && s.NextAfter <= 180 && Rephrase(s.Query, s.Next) {
			g.Rephrased++
		}
		if s.Accepted && Failed(s) == "" {
			g.Succeeded++
		}
	}
	return g
}
