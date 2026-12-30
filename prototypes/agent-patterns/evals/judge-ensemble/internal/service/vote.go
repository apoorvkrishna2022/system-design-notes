package service

import (
	"math"

	"prototypes/agent-patterns/evals/judge-ensemble/internal/domain"
)

// Rule turns votes into a decision.
type Rule func([]domain.Vote) domain.Decision

func tally(votes []domain.Vote) (flag, clean int) {
	for _, v := range votes {
		switch v {
		case domain.Flag:
			flag++
		case domain.Clean:
			clean++
		}
	}
	return
}

// Quorum wraps a rule: with fewer than min usable votes the panel does not
// pretend to have an opinion.
func Quorum(min int, rule Rule) Rule {
	return func(v []domain.Vote) domain.Decision {
		if f, c := tally(v); f+c < min {
			return domain.Escalate
		}
		return rule(v)
	}
}

// Majority escalates ties.
func Majority(v []domain.Vote) domain.Decision {
	switch f, c := tally(v); {
	case f > c:
		return domain.DecideFlag
	case c > f:
		return domain.DecideClean
	}
	return domain.Escalate
}

// AnyFlag favours recall: one objection is enough.
func AnyFlag(v []domain.Vote) domain.Decision {
	switch f, c := tally(v); {
	case f > 0:
		return domain.DecideFlag
	case c > 0:
		return domain.DecideClean
	}
	return domain.Escalate
}

// Unanimous favours precision, and escalates any split.
func Unanimous(v []domain.Vote) domain.Decision {
	switch f, c := tally(v); {
	case f > 0 && c == 0:
		return domain.DecideFlag
	case c > 0 && f == 0:
		return domain.DecideClean
	}
	return domain.Escalate
}

// Stats scores decisions against human labels. Escalations are reported
// separately instead of being silently counted as right or wrong.
type Stats struct {
	TP, FP, FN, TN, Escalated int
}

// Add records one decision.
func (s *Stats) Add(d domain.Decision, defect bool) {
	switch {
	case d == domain.Escalate:
		s.Escalated++
	case d == domain.DecideFlag && defect:
		s.TP++
	case d == domain.DecideFlag:
		s.FP++
	case defect:
		s.FN++
	default:
		s.TN++
	}
}

// Recall is the share of decided defects that were caught.
func (s Stats) Recall() float64 { return float64(s.TP) / float64(s.TP+s.FN) }

// Precision is the share of flags that were right.
func (s Stats) Precision() float64 { return float64(s.TP) / float64(s.TP+s.FP) }

// Accuracy is over decided items only.
func (s Stats) Accuracy() float64 { return float64(s.TP+s.TN) / float64(s.TP+s.TN+s.FP+s.FN) }

// ErrorCorrelation is the phi coefficient between two judges' mistakes: 1 means
// they are wrong on exactly the same items (a second opinion adds nothing), 0
// means their mistakes are unrelated. wrongA and wrongB are per-item flags.
func ErrorCorrelation(wrongA, wrongB []bool) float64 {
	var n [2][2]float64
	b2i := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for i := range min(len(wrongA), len(wrongB)) {
		n[b2i(wrongA[i])][b2i(wrongB[i])]++
	}
	den := (n[1][0] + n[1][1]) * (n[0][0] + n[0][1]) * (n[0][1] + n[1][1]) * (n[0][0] + n[1][0])
	if den == 0 {
		return math.NaN()
	}
	return (n[1][1]*n[0][0] - n[1][0]*n[0][1]) / math.Sqrt(den)
}
