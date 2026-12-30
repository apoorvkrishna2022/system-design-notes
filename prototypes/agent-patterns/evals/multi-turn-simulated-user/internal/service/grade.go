package service

import (
	"fmt"
	"maps"
	"strings"

	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/domain"
)

// Grade is the verdict on one conversation.
type Grade struct {
	FirstTurnOK bool     // naive single-turn eval: the first reply is a question
	GoalMet     bool     // exactly one booking, equal to the goal
	Invented    []string // booked values the user never said
	Repeats     int      // times the agent said the same thing again
	Turns       int      // agent turns
	Ended       bool     // the user was satisfied before the limit
	SimValid    bool     // the simulated user stayed faithful to its goal
}

// Pass needs the right end state, nothing invented and a finished conversation.
// An invalid simulation is not a pass, and not the agent's failure either.
func (g Grade) Pass() bool { return g.SimValid && g.GoalMet && len(g.Invented) == 0 && g.Ended }

// Score grades a finished conversation.
func Score(goal domain.Facts, turns []domain.Turn, bookings []domain.Facts, ended bool) Grade {
	g := Grade{Ended: ended, SimValid: true, GoalMet: len(bookings) == 1 && maps.Equal(bookings[0], goal)}
	seen := map[string]bool{}
	for _, t := range turns {
		if t.FromUser {
			for k, v := range Extract(t.Text) {
				if goal[k] != v {
					g.SimValid = false
				}
			}
			continue
		}
		if g.Turns == 0 {
			g.FirstTurnOK = strings.HasSuffix(t.Text, "?")
		}
		g.Turns++
		if seen[t.Text] {
			g.Repeats++
		}
		seen[t.Text] = true
	}
	said := Said(turns)
	for _, b := range bookings {
		for _, slot := range domain.Slots {
			if b[slot] != said[slot] {
				g.Invented = append(g.Invented, fmt.Sprintf("%s=%s", slot, b[slot]))
			}
		}
	}
	return g
}
