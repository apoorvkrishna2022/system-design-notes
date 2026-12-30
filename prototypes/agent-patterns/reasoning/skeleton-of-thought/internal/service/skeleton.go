// Package service implements skeleton-of-thought: one call writes a short
// outline, then the points are expanded by concurrent calls and joined in
// outline order. It buys latency, not reasoning quality.
package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	kit "prototypes/agent-patterns/internal/agentkit"
)

var pointRe = regexp.MustCompile(`^\d{1,2}\.\s+(.+)$`)

// ErrNoSkeleton means the outline had no numbered points.
var ErrNoSkeleton = errors.New("no numbered points in skeleton")

// Failed marks a point that could not be expanded.
const Failed = "(could not be expanded)"

// Section is one expanded point.
type Section struct{ Title, Body string }

// Writer holds the limits.
type Writer struct {
	model       kit.Model
	trace       *kit.Trace
	MaxPoints   int
	Concurrency int
}

// New builds a writer.
func New(m kit.Model, tr *kit.Trace) *Writer {
	return &Writer{model: m, trace: tr, MaxPoints: 5, Concurrency: 3}
}

// Skeleton asks for the outline.
func (w *Writer) Skeleton(ctx context.Context, question string) ([]string, error) {
	text, err := kit.Ask(ctx, w.model, "skeleton",
		"Give a numbered outline of the answer, 3 to 5 words per point. No explanations.", question)
	if err != nil {
		return nil, err
	}
	var points []string
	for _, line := range strings.Split(text, "\n") {
		if m := pointRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil && len(points) < w.MaxPoints {
			points = append(points, m[1])
		}
	}
	if len(points) == 0 {
		return nil, ErrNoSkeleton
	}
	return points, nil
}

// Expand fills in the points concurrently. Each goroutine writes only its own
// slice element, so order is kept without a lock. A point that fails twice is
// marked rather than losing the whole answer.
func (w *Writer) Expand(ctx context.Context, question string, points []string) []Section {
	out := make([]Section, len(points))
	slots := make(chan struct{}, max(w.Concurrency, 1))
	var wg sync.WaitGroup
	for i, point := range points {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			out[i] = Section{Title: point, Body: Failed}
			prompt := fmt.Sprintf("Question: %s\nWrite one or two sentences for this point only: %s", question, point)
			for range 2 {
				body, err := kit.Ask(ctx, w.model, fmt.Sprintf("point-%d", i+1), "Be brief.", prompt)
				if err == nil {
					out[i].Body = body
					return
				}
				w.trace.Log("", "retry", "point %d: %v", i+1, err)
			}
		})
	}
	wg.Wait()
	return out
}

// Write runs both stages.
func (w *Writer) Write(ctx context.Context, question string) ([]Section, error) {
	points, err := w.Skeleton(ctx, question)
	if err != nil {
		return nil, err
	}
	return w.Expand(ctx, question, points), nil
}
