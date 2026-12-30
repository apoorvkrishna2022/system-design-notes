package agentkit

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"unicode"
)

// Trace prints what an agent saw and did. A nil *Trace is silent, so tests can
// pass nil. Safe for concurrent use.
type Trace struct {
	mu    sync.Mutex
	w     io.Writer
	Width int // longest text shown per entry, default 300
}

// NewTrace writes to w.
func NewTrace(w io.Writer) *Trace { return &Trace{w: w, Width: 300} }

// Section prints a heading.
func (t *Trace) Section(format string, a ...any) {
	t.line("\n== " + clean(fmt.Sprintf(format, a...), 0) + " ==")
}

// Log prints one labelled entry.
func (t *Trace) Log(agent, label, format string, a ...any) {
	if t == nil {
		return
	}
	if agent != "" {
		agent = "[" + clean(agent, 40) + "] "
	}
	t.line(fmt.Sprintf("%s%-7s %s", agent, label, clean(fmt.Sprintf(format, a...), t.Width)))
}

func (t *Trace) line(s string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	fmt.Fprintln(t.w, s)
}

// clean makes untrusted model and tool text safe for a terminal: one line, no
// escape sequences, bounded length.
func clean(s string, width int) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return ' '
		}
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s)
	if r := []rune(s); width > 0 && len(r) > width {
		return string(r[:width]) + "..."
	}
	return s
}

// Traced wraps a model so that each prompt, tool result, reply and tool call is
// printed. Only the newest message is shown: earlier ones were already printed.
func Traced(m Model, t *Trace) Model { return traced{m, t} }

type traced struct {
	m Model
	t *Trace
}

func (tr traced) Complete(ctx context.Context, req Request) (*Response, error) {
	if n := len(req.Messages); n > 0 {
		last := req.Messages[n-1]
		for _, r := range last.ToolResults {
			label := "result"
			if r.IsError {
				label = "error"
			}
			tr.t.Log(req.Agent, label, "%s", r.Content)
		}
		if last.Text != "" {
			tr.t.Log(req.Agent, "prompt", "%s", last.Text)
		}
	}
	resp, err := tr.m.Complete(ctx, req)
	if err != nil {
		tr.t.Log(req.Agent, "failed", "%v", err)
		return nil, err
	}
	if resp.Message.Text != "" {
		tr.t.Log(req.Agent, "model", "%s", resp.Message.Text)
	}
	for _, c := range resp.Message.ToolCalls {
		tr.t.Log(req.Agent, "call", "%s %s", c.Name, c.Args)
	}
	if err := resp.Err(); err != nil {
		tr.t.Log(req.Agent, "stop", "%v", err)
	}
	return resp, nil
}
