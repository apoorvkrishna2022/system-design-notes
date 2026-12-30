package service

import (
	"fmt"

	"prototypes/agent-patterns/reflection/generator-verifier/internal/domain"
	"prototypes/agent-patterns/reflection/internal/expr"
)

type Verdict struct {
	Formula string
	Passed  bool
	Reason  string // may be shown to the generator: it never contains hidden cases
}

// Verify is deterministic code, independent of whatever wrote the formula.
func Verify(p domain.Problem, formula string) Verdict {
	v := Verdict{Formula: formula}
	for i, cases := range [][]domain.Case{p.Public, p.Hidden} {
		for _, c := range cases {
			got, err := expr.Eval(formula, map[string]int64{"n": c.N})
			switch {
			case err != nil:
				v.Reason = "not a valid expression: " + err.Error()
				if i == 1 {
					v.Reason = "fails a hidden test"
				}
				return v
			case got != c.Want && i == 0:
				v.Reason = fmt.Sprintf("n=%d gave %d, want %d", c.N, got, c.Want)
				return v
			case got != c.Want:
				v.Reason = "fails a hidden test"
				return v
			}
		}
	}
	v.Passed, v.Reason = true, "passes all public and hidden tests"
	return v
}
