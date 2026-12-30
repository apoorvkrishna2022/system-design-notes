// Package domain holds the vocabulary of A-versus-B judging.
package domain

// Pair is one question answered by the old system and the new one.
type Pair struct {
	ID        string
	Question  string
	Baseline  string
	Candidate string
}

// Winner is a result expressed in terms of systems, never of screen positions.
type Winner string

const (
	Candidate Winner = "candidate"
	Baseline  Winner = "baseline"
	Tie       Winner = "tie"
	// Invalid means the judge's reply could not be read. It is not a tie.
	Invalid Winner = "invalid"
)

// Tally summarises a run.
type Tally struct {
	Wins, Losses, Ties, Invalid int
	// Consistent counts pairs where swapping the order did not change which
	// answer won. Only filled by the swapped protocol.
	Consistent, Judged int
}
