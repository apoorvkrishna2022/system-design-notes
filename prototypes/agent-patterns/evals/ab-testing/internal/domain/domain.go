// Package domain holds variants, exposures and test results.
package domain

// Arm counts one variant.
type Arm struct {
	Users, Successes int
}

// Rate is the success proportion.
func (a Arm) Rate() float64 {
	if a.Users == 0 {
		return 0
	}
	return float64(a.Successes) / float64(a.Users)
}

// Result is the analysis of one experiment.
type Result struct {
	A, B      Arm
	Diff      float64 // B minus A
	Low, High float64 // 95% interval of Diff
	P         float64 // two-sided p-value
	SRMP      float64 // p-value that the traffic split is as designed
}

// Ticket is one kind of user request; a good reply contains Need.
type Ticket struct{ ID, Text, Need string }
