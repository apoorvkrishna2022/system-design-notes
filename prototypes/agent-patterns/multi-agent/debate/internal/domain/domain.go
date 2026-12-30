// Package domain describes positions taken in a debate.
package domain

// Position is one debater's view in one round.
type Position struct {
	Round    int
	Debater  string
	Reason   string
	Answer   int
	Answered bool // false when no "ANSWER: n" line could be read
}

// Verdict is the outcome.
type Verdict struct {
	Answer   int
	Votes    int  // debaters holding it in the last round
	Verified bool // passed the code check, not just the vote
}
