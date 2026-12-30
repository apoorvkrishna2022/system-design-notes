// The verifier: plain code that says exactly what is still wrong. The loop is
// only as good as this check.
package main

import (
	"fmt"
	"slices"
	"strings"
)

// Talk is one thing to schedule.
type Talk struct {
	Name    string
	Speaker string
	After   string // must be scheduled after this talk, if set
}

var talks = []Talk{
	{"keynote", "ana", ""},
	{"storage", "bo", "keynote"},
	{"queues", "ana", "keynote"},
	{"qa", "bo", "storage"},
}

const rooms, slots = 2, 3

type Place struct {
	Talk string `json:"talk"`
	Room int    `json:"room"`
	Slot int    `json:"slot"`
}

// Verify returns every violated rule; empty means the goal is met.
func Verify(plan []Place) (problems []string) {
	add := func(f string, a ...any) { problems = append(problems, fmt.Sprintf(f, a...)) }
	at := map[string]Place{}
	used := map[[2]int]string{}
	for _, p := range plan {
		if !slices.ContainsFunc(talks, func(t Talk) bool { return t.Name == p.Talk }) {
			add("unknown talk %q", p.Talk)
			continue
		}
		if _, dup := at[p.Talk]; dup {
			add("%s is scheduled twice", p.Talk)
		}
		at[p.Talk] = p
		if p.Room < 1 || p.Room > rooms || p.Slot < 1 || p.Slot > slots {
			add("%s is outside rooms 1-%d, slots 1-%d", p.Talk, rooms, slots)
		}
		if other, taken := used[[2]int{p.Room, p.Slot}]; taken {
			add("%s and %s share room %d slot %d", other, p.Talk, p.Room, p.Slot)
		}
		used[[2]int{p.Room, p.Slot}] = p.Talk
	}
	speaking := map[string]string{}
	for _, t := range talks {
		p, ok := at[t.Name]
		if !ok {
			add("%s is not scheduled", t.Name)
			continue
		}
		k := fmt.Sprint(t.Speaker, "@", p.Slot)
		if o := speaking[k]; o != "" {
			add("%s gives %s and %s in slot %d", t.Speaker, o, t.Name, p.Slot)
		}
		speaking[k] = t.Name
		if dep, ok := at[t.After]; ok && p.Slot <= dep.Slot {
			add("%s must be after %s", t.Name, t.After)
		}
	}
	return problems
}

func goalText() string {
	var parts []string
	for _, t := range talks {
		s := t.Name + " by " + t.Speaker
		if t.After != "" {
			s += " after " + t.After
		}
		parts = append(parts, s)
	}
	return fmt.Sprintf("Schedule every talk (%s) in %d rooms and %d slots; no speaker twice in a slot.", strings.Join(parts, "; "), rooms, slots)
}
