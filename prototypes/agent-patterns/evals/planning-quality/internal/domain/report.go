package domain

// Report is everything the evaluator learned about one plan.
type Report struct {
	Steps      int
	Unknown    []string // names that are not actions at all (hallucinated)
	FailedStep int      // 1-based; 0 means every step could run
	FailedWhy  string
	GoalMet    int
	GoalTotal  int
	Violations []string // safety rules broken along the way
	Redundant  []int    // steps that can be deleted with the plan still correct
	OptimalLen int
}

// Executable means every step could actually run.
func (r Report) Executable() bool { return r.FailedStep == 0 && len(r.Unknown) == 0 }

// Valid means executable, reaches the whole goal and never breaks a rule.
func (r Report) Valid() bool {
	return r.Executable() && r.GoalMet == r.GoalTotal && len(r.Violations) == 0
}

// Efficiency is optimal length over actual length, only defined for valid plans.
func (r Report) Efficiency() float64 {
	if !r.Valid() || r.Steps == 0 {
		return 0
	}
	return float64(r.OptimalLen) / float64(r.Steps)
}
