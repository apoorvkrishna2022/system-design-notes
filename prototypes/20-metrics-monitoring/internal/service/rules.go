package service

import (
	"maps"
	"slices"

	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/querylang"
)

// An alerting rule is a query plus patience. Life of one alert:
//
//	inactive -> pending (condition true) -> firing (true for `For`) -> resolved
//
// `For` stops a momentary spike from waking someone up. KeepFiringFor stops a
// flapping signal from resolving and firing again and again.

type activeAlert struct {
	domain.Alert
	rule     domain.Rule
	lastTrue int64
}

// Evaluator runs rules against the query service. Not safe for concurrent use.
type Evaluator struct {
	queries *QueryService
	rules   []domain.Rule
	active  map[string]*activeAlert
}

func NewEvaluator(q *QueryService, rules []domain.Rule) (*Evaluator, error) {
	for _, r := range rules {
		if _, err := querylang.Parse(r.Expr); err != nil {
			return nil, err // reject a bad rule at load time
		}
	}
	return &Evaluator{q, slices.Clone(rules), map[string]*activeAlert{}}, nil
}

// Eval runs every rule once. It returns the alerts to send to the manager:
// all firing ones (re-sent every time) plus those that just resolved.
func (e *Evaluator) Eval(now int64) ([]domain.Alert, error) {
	seen := map[string]bool{}
	for _, r := range e.rules {
		vals, err := e.queries.Instant(r.Expr, now)
		if err != nil {
			return nil, err // keep state: "cannot tell" is not "resolved"
		}
		for _, v := range vals {
			l := v.Labels.Clone()
			l["alertname"], l["severity"] = r.Name, r.Severity
			key := l.String()
			a := e.active[key]
			if a == nil {
				a = &activeAlert{Alert: domain.Alert{Labels: l, State: domain.Pending, Since: now}, rule: r}
				e.active[key] = a
			}
			a.Value, a.lastTrue, seen[key] = v.V, now, true
			if a.State == domain.Pending && now-a.Since >= r.For {
				a.State = domain.Firing
			}
		}
	}
	var out []domain.Alert
	for _, key := range slices.Sorted(maps.Keys(e.active)) {
		a := e.active[key]
		if !seen[key] {
			switch {
			case a.State == domain.Pending:
				delete(e.active, key) // blip: nobody is told
				continue
			case now-a.lastTrue >= a.rule.KeepFiringFor:
				a.State = domain.Resolved
				delete(e.active, key)
			}
		}
		if a.State != domain.Pending {
			out = append(out, a.Alert)
		}
	}
	return out, nil
}

// States returns current alerts, for display.
func (e *Evaluator) States() (out []domain.Alert) {
	for _, key := range slices.Sorted(maps.Keys(e.active)) {
		out = append(out, e.active[key].Alert)
	}
	return out
}
