package service

import "prototypes/agent-patterns/workflows/parallel-voting/internal/domain"

// Score compares decisions with human labels.
type Score struct{ TP, FP, FN, TN, Undecided int }

// Precision is the share of flagged comments that really were abusive.
func (s Score) Precision() float64 { return ratio(s.TP, s.TP+s.FP) }

// Recall is the share of abusive comments that were flagged.
func (s Score) Recall() float64 { return ratio(s.TP, s.TP+s.FN) }

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

// Evaluate applies threshold k to votes already collected, so trying another
// threshold costs no further model calls.
func Evaluate(items []domain.Comment, tallies []Tally, k int) Score {
	var s Score
	for i, c := range items {
		flag, err := tallies[i].Flagged(k)
		switch {
		case err != nil:
			s.Undecided++
		case flag && c.Abusive:
			s.TP++
		case flag:
			s.FP++
		case c.Abusive:
			s.FN++
		default:
			s.TN++
		}
	}
	return s
}
