// Package demo narrates the step-back scenarios.
package demo

import (
	"context"
	"fmt"
	"io"
	"math"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/step-back/internal/domain"
	"prototypes/agent-patterns/reasoning/step-back/internal/repository"
	"prototypes/agent-patterns/reasoning/step-back/internal/service"
)

// Question changes temperature and volume together.
var Question = domain.Question{
	Text:    "A sealed amount of ideal gas has its absolute temperature doubled and its volume made 8 times larger. By what factor does the pressure change?",
	Changes: map[string]float64{"T": 2, "V": 8},
}

// Truth applies the ideal gas law.
func Truth() float64 {
	p, _ := repository.Default().Get("ideal-gas")
	return p.Factor(Question)
}

// Script picks a principle that does not apply first.
func Script() *kit.Fake {
	return kit.NewFake().
		On("abstract", kit.Say("Principle: boyle"), kit.Say("Principle: ideal-gas")).
		On("apply", kit.Say("Factor: 0.25"))
}

// Run executes the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	for _, sc := range []struct {
		title string
		fake  *kit.Fake
		back  bool
	}{
		{"1. direct answer jumps to the details", kit.NewFake(kit.Say("Factor: 0.125")), false},
		{"2. step back to the principle, after rejecting a wrong one", Script(), true},
		{"3. failure: only inapplicable principles", kit.NewFake().Default(kit.Say("Principle: gay-lussac")), true},
	} {
		live, err := opts.Select(sc.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 5})
		r := service.New(kit.Traced(kit.Limit(live, budget), tr), repository.Default(), tr)
		tr.Section("%s", sc.title)
		solve := r.Direct
		if sc.back {
			solve = r.StepBack
		}
		res, err := solve(ctx, Question)
		if err != nil {
			fmt.Fprintln(w, "gave up:", err)
		} else {
			fmt.Fprintf(w, "factor %g, principle %q, correct=%t (truth %g)\n",
				res.Factor, res.Principle, math.Abs(res.Factor-Truth()) < 1e-9, Truth())
		}
		fmt.Fprintln(w, "cost:", budget)
	}
	return nil
}
