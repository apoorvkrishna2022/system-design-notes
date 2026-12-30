package demo

import (
	"context"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// sample prints the prompt and reply of the first n model calls and stays quiet
// afterwards, so the trace is readable. Demos call the model sequentially.
func sample(m kit.Model, w io.Writer, n int) kit.Model {
	return &sampled{plain: m, traced: kit.Traced(m, kit.NewTrace(w)), left: n}
}

type sampled struct {
	plain, traced kit.Model
	left          int
}

func (s *sampled) Complete(ctx context.Context, req kit.Request) (*kit.Response, error) {
	if s.left > 0 {
		s.left--
		return s.traced.Complete(ctx, req)
	}
	return s.plain.Complete(ctx, req)
}
