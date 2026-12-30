package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Status of a check. Larger is worse, so combining is just max or min.
type Status int

const (
	Up Status = iota
	Degraded
	Down
)

func (s Status) String() string { return [...]string{"UP", "DEGRADED", "DOWN"}[s] }

// Result mirrors the shape of the tree that produced it.
type Result struct {
	Name     string
	Status   Status
	Children []Result
}

// Check is the component interface: leaves and groups both implement it, so
// callers never ask which one they hold.
type Check interface {
	Run(ctx context.Context) Result
}

// Probe is a leaf: one dependency. Ping stands for a TCP dial or SELECT 1.
type Probe struct {
	Name string
	Ping func(ctx context.Context) error
}

func (p Probe) Run(ctx context.Context) Result {
	// Buffered so a probe that ignores ctx can still finish and exit.
	done := make(chan error, 1)
	go func() { done <- p.Ping(ctx) }()
	select {
	case err := <-done:
		if err == nil {
			return Result{Name: p.Name, Status: Up}
		}
	case <-ctx.Done():
	}
	return Result{Name: p.Name, Status: Down}
}

// Policy decides how children combine.
type Policy int

const (
	All      Policy = iota // every child is required
	Any                    // redundancy: one healthy child keeps us serving
	Optional               // failure only degrades the parent
)

// Group is the composite node.
type Group struct {
	Name     string
	Policy   Policy
	Children []Check
}

// Run checks children concurrently, so latency is the slowest branch and not
// the sum.
func (g Group) Run(ctx context.Context) Result {
	res := Result{Name: g.Name, Children: make([]Result, len(g.Children))}
	var wg sync.WaitGroup
	for i, c := range g.Children {
		wg.Go(func() { res.Children[i] = c.Run(ctx) })
	}
	wg.Wait()
	res.Status = combine(g.Policy, res.Children)
	return res
}

func combine(p Policy, rs []Result) Status {
	if len(rs) == 0 {
		return Up
	}
	worst, best := Up, Down
	for _, r := range rs {
		worst, best = max(worst, r.Status), min(best, r.Status)
	}
	switch p {
	case Any:
		if best == Up && worst != Up {
			return Degraded // serving, but redundancy is lost
		}
		return best
	case Optional:
		return min(worst, Degraded)
	}
	return worst
}

// Render prints the tree; recursion is the natural way to walk a composite.
func Render(r Result, depth int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s%-*s %s\n", strings.Repeat("  ", depth+1), 22-2*depth, r.Name, r.Status)
	for _, c := range r.Children {
		b.WriteString(Render(c, depth+1))
	}
	return b.String()
}

// fake builds a probe with a fixed latency and outcome.
func fake(name string, latency time.Duration, fail bool) Probe {
	return Probe{Name: name, Ping: func(ctx context.Context) error {
		select {
		case <-time.After(latency):
		case <-ctx.Done():
			return ctx.Err()
		}
		if fail {
			return errors.New("refused")
		}
		return nil
	}}
}
