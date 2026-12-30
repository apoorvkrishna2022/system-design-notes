// Package demo times sequential against parallel expansion. The delays are
// simulated; the timings printed are measured.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/skeleton-of-thought/internal/service"
)

// Question is an open explanation task, where the pattern fits.
const Question = "How can a web service survive a traffic spike?"

const outline = "1. Cache hot reads\n2. Queue slow writes\n3. Shed excess load"

var bodies = []string{
	"Serve repeated reads from memory so the database sees only misses.",
	"Accept the write, put it on a queue and let workers drain it at a steady rate.",
	"Reject low priority requests early so the important ones still finish.",
}

// Slow adds latency to a step.
func Slow(d time.Duration, s kit.Step) kit.Step {
	return func(r kit.Request) (*kit.Response, error) {
		time.Sleep(d)
		return s(r)
	}
}

// Script gives each point its own queue, so concurrency cannot mix replies up.
func Script(delay time.Duration) *kit.Fake {
	f := kit.NewFake().On("skeleton", kit.Say(outline))
	for i, b := range bodies {
		f.On(fmt.Sprintf("point-%d", i+1), Slow(delay, kit.Say(b)))
	}
	return f
}

// Broken fails point 2 on every attempt.
func Broken() *kit.Fake {
	down := kit.Fail(errors.New("simulated: overloaded"))
	return kit.NewFake().On("skeleton", kit.Say(outline)).
		On("point-1", kit.Say(bodies[0])).On("point-2", down, down).On("point-3", kit.Say(bodies[2]))
}

// Run executes the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	for _, sc := range []struct {
		title       string
		fake        *kit.Fake
		concurrency int
	}{
		{"1. baseline: expand points one at a time", Script(200 * time.Millisecond), 1},
		{"2. skeleton of thought: expand in parallel", Script(200 * time.Millisecond), 3},
		{"3. failure: one expansion keeps failing", Broken(), 3},
	} {
		live, err := opts.Select(sc.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 12})
		writer := service.New(kit.Limit(live, budget), tr)
		writer.Concurrency = sc.concurrency
		tr.Section("%s", sc.title)
		start := time.Now()
		sections, err := writer.Write(ctx, Question)
		if err != nil {
			fmt.Fprintln(w, "gave up:", err)
		} else {
			for i, s := range sections {
				tr.Log("", "answer", "%d. %s: %s", i+1, s.Title, s.Body)
			}
		}
		fmt.Fprintf(w, "elapsed %v (includes simulated model latency)\ncost: %s\n",
			time.Since(start).Round(10*time.Millisecond), budget)
	}
	return nil
}
