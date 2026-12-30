package main

import (
	"slices"
	"strings"
	"time"
)

// Part is one line of an order, tagged so results can be put back together.
type Part struct {
	OrderID string // correlation ID
	Index   int
	Total   int // lets the aggregator know when the set is complete
	Item    string
}

type Result struct {
	Part
	Warehouse string
}

type Order struct {
	ID    string
	Items []string
}

// Split turns one order into independently processable parts.
func Split(o Order) []Part {
	parts := make([]Part, len(o.Items))
	for i, item := range o.Items {
		parts[i] = Part{o.ID, i, len(o.Items), item}
	}
	return parts
}

// Shipment is the aggregate. Missing lists indexes that never arrived.
type Shipment struct {
	OrderID string
	Results []Result
	Missing []int
}

type group struct {
	got      map[int]Result
	total    int
	deadline time.Time
}

// Aggregator is stateful: it holds partial groups until complete or expired.
// Production systems must persist this state or a restart loses it.
type Aggregator struct {
	groups  map[string]*group
	done    map[string]bool
	timeout time.Duration
	Ignored int // duplicates and latecomers
}

func NewAggregator(timeout time.Duration) *Aggregator {
	return &Aggregator{groups: map[string]*group{}, done: map[string]bool{}, timeout: timeout}
}

// Add records a result and returns the shipment once the last part is in.
func (a *Aggregator) Add(r Result, now time.Time) (Shipment, bool) {
	if a.done[r.OrderID] {
		a.Ignored++
		return Shipment{}, false
	}
	g := a.groups[r.OrderID]
	if g == nil {
		g = &group{got: map[int]Result{}, total: r.Total, deadline: now.Add(a.timeout)}
		a.groups[r.OrderID] = g
	}
	if _, dup := g.got[r.Index]; dup {
		a.Ignored++
		return Shipment{}, false
	}
	g.got[r.Index] = r
	if len(g.got) < g.total {
		return Shipment{}, false
	}
	return a.finish(r.OrderID), true
}

// Expire releases groups that waited too long, as partial shipments.
func (a *Aggregator) Expire(now time.Time) (out []Shipment) {
	for id, g := range a.groups {
		if !now.Before(g.deadline) {
			out = append(out, a.finish(id))
		}
	}
	slices.SortFunc(out, func(x, y Shipment) int { return strings.Compare(x.OrderID, y.OrderID) })
	return out
}

// finish restores the original item order and forgets the group.
func (a *Aggregator) finish(id string) Shipment {
	g := a.groups[id]
	s := Shipment{OrderID: id}
	for i := range g.total {
		if r, ok := g.got[i]; ok {
			s.Results = append(s.Results, r)
		} else {
			s.Missing = append(s.Missing, i)
		}
	}
	delete(a.groups, id)
	a.done[id] = true // grows forever here; expire these entries in production
	return s
}
