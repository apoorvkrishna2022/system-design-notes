// Package domain describes the announce, bid, award cycle.
package domain

// Task is announced to all contractors. Check verifies a result in code.
type Task struct {
	ID, Description string
	Check           func(result string) error
}

// Bid is a contractor's offer. Every field is a claim, not a fact.
type Bid struct {
	Contractor string  `json:"-"`
	Accept     bool    `json:"accept"`
	Cost       int     `json:"cost"`
	Confidence float64 `json:"confidence"`
}

// Contractor is a bidder with a track record.
type Contractor struct {
	Name, System string
	Won, Passed  int
}

// Reliability is the share of awarded tasks that passed, starting at 1/2
// (Laplace smoothing) so newcomers get a chance.
func (c Contractor) Reliability() float64 { return float64(c.Passed+1) / float64(c.Won+2) }
