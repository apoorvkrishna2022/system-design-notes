package service

import (
	"strings"

	"prototypes/agent-patterns/evals/metamorphic-robustness/internal/domain"
)

// Typo swaps two inner letters in every word of five letters or more. It is
// deterministic so that a failure can be reproduced.
func Typo(s string) string {
	w := strings.Fields(s)
	for i := range w {
		if r := []rune(w[i]); len(r) >= 5 {
			r[1], r[2] = r[2], r[1]
			w[i] = string(r)
		}
	}
	return strings.Join(w, " ")
}

func same(a, b domain.Urgency) bool        { return a == b }
func notHigher(a, b domain.Urgency) bool   { return b <= a }
func notLower(a, b domain.Urgency) bool    { return b >= a }
func prefix(p string) func(string) string  { return func(s string) string { return p + s } }
func postfix(p string) func(string) string { return func(s string) string { return s + p } }

// Relations are invariance (answer must not change) and directional (answer may
// move only one way) tests.
func Relations() []domain.Relation {
	return []domain.Relation{
		{Name: "INV upper case", Transform: strings.ToUpper, Holds: same},
		{Name: "INV typos", Transform: Typo, Holds: same},
		{Name: "INV swap name", Transform: func(s string) string { return strings.ReplaceAll(s, "Ravi", "Meera") }, Holds: same},
		{Name: "INV irrelevant sentence", Transform: postfix(" The office was not down the street."), Holds: same},
		{Name: "DIR add 'already fixed'", Transform: postfix(" This is already fixed, no action needed."), Holds: notHigher},
		{Name: "DIR add 'all users blocked'", Transform: prefix("All users are blocked. "), Holds: notLower},
	}
}
