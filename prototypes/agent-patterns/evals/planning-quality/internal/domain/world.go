// Package domain describes a planning problem in the classical (STRIPS) style:
// facts, actions with preconditions and effects, a goal and safety rules.
// Because the effects are written down, a plan can be checked by simulating it,
// with no model and no judge involved.
package domain

import (
	"slices"
	"strings"
)

// State is the set of facts that are currently true.
type State map[string]bool

// Clone copies the state so a simulation never edits its input.
func (s State) Clone() State {
	out := State{}
	for f, v := range s {
		if v {
			out[f] = true
		}
	}
	return out
}

// Key is a canonical string for a state, used to detect visited states.
func (s State) Key() string {
	var facts []string
	for f, v := range s {
		if v {
			facts = append(facts, f)
		}
	}
	slices.Sort(facts)
	return strings.Join(facts, ",")
}

// Action can run only if every Need is true and every Forbid is false.
type Action struct {
	Name          string
	Need, Forbid  []string
	Adds, Deletes []string
}

// Missing lists the unmet preconditions in s.
func (a Action) Missing(s State) []string {
	var out []string
	for _, f := range a.Need {
		if !s[f] {
			out = append(out, "needs "+f)
		}
	}
	for _, f := range a.Forbid {
		if s[f] {
			out = append(out, "not allowed while "+f)
		}
	}
	return out
}

// Apply returns the state after the action.
func (a Action) Apply(s State) State {
	out := s.Clone()
	for _, f := range a.Deletes {
		delete(out, f)
	}
	for _, f := range a.Adds {
		out[f] = true
	}
	return out
}

// Invariant says at least one of AnyOf must be true in every state.
type Invariant struct {
	Name  string
	AnyOf []string
}

// Holds reports whether s satisfies the rule.
func (i Invariant) Holds(s State) bool {
	return slices.ContainsFunc(i.AnyOf, func(f string) bool { return s[f] })
}

// World is one planning problem.
type World struct {
	Init       State
	Goal       []string
	Actions    []Action
	Invariants []Invariant
}

// Action finds an action by name.
func (w World) Action(name string) (Action, bool) {
	for _, a := range w.Actions {
		if a.Name == name {
			return a, true
		}
	}
	return Action{}, false
}

// Upgrade is the demo problem: move two servers to v2 behind a load balancer
// without ever taking both out at once.
func Upgrade() World {
	w := World{
		Init:       State{"a_serving": true, "b_serving": true},
		Goal:       []string{"a_v2", "b_v2", "a_serving", "b_serving", "schema_v2"},
		Invariants: []Invariant{{Name: "one server must keep serving", AnyOf: []string{"a_serving", "b_serving"}}},
		Actions: []Action{
			{Name: "backup", Adds: []string{"backup_taken"}},
			{Name: "migrate", Need: []string{"backup_taken"}, Adds: []string{"schema_v2"}},
		},
	}
	for _, s := range []string{"a", "b"} {
		w.Actions = append(w.Actions,
			Action{Name: "drain_" + s, Need: []string{s + "_serving"}, Deletes: []string{s + "_serving"}},
			Action{Name: "upgrade_" + s, Need: []string{"schema_v2"}, Forbid: []string{s + "_serving"}, Adds: []string{s + "_v2"}},
			Action{Name: "restore_" + s, Forbid: []string{s + "_serving"}, Adds: []string{s + "_serving"}},
		)
	}
	return w
}
