package service

import (
	"strings"
	"unicode"

	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/domain"
)

var days = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

// Extract finds booking facts in a sentence. It is a deliberately small word
// spotter for this demo's phrasing ("Friday", "19:30", "4 people", "outdoor"),
// not language understanding. A later mention overrides an earlier one.
func Extract(text string) domain.Facts {
	f := domain.Facts{}
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ':' })
	for i, w := range words {
		for _, d := range days {
			if w == d {
				f["day"] = d
			}
		}
		if len(w) == 5 && w[2] == ':' {
			f["time"] = w
		}
		if w == "people" && i > 0 {
			f["party"] = words[i-1]
		}
		if w == "outdoor" || w == "indoor" {
			f["seating"] = w
		}
	}
	return f
}

// Said merges the facts from every user turn: what the agent is entitled to know.
func Said(turns []domain.Turn) domain.Facts {
	f := domain.Facts{}
	for _, t := range turns {
		if t.FromUser {
			for k, v := range Extract(t.Text) {
				f[k] = v
			}
		}
	}
	return f
}
