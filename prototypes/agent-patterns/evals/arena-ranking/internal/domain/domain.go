// Package domain holds the vote record.
package domain

// Vote is one head-to-head result. ScoreA is 1 (A won), 0 (B won) or 0.5 (tie).
type Vote struct {
	A, B   int
	ScoreA float64
}
