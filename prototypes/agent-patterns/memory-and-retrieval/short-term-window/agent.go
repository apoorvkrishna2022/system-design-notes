package main

import (
	"context"
	"fmt"
	"io"
	"slices"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/history"
)

// lastN is the naive window: it cuts wherever the count says.
func lastN(msgs []kit.Message, n int) []kit.Message {
	return msgs[max(0, len(msgs)-n):]
}

// window keeps the newest whole units that fit the token limit. With pin, the
// first message (who the user is, what they want) is always kept.
func window(msgs []kit.Message, limit int, pin bool) []kit.Message {
	units := history.Units(msgs)
	var head []kit.Message
	if pin && len(units) > 1 {
		head, units = units[0], units[1:]
		limit -= history.Tokens(head...)
	}
	start := len(units)
	for start > 0 {
		cost := history.Tokens(units[start-1]...)
		if cost > limit && start < len(units) { // the newest unit always stays
			break
		}
		limit -= cost
		start--
	}
	return append(slices.Clone(head), slices.Concat(units[start:]...)...)
}

// conversation is a hand-written history with one tool round in the middle.
func conversation() []kit.Message {
	call := kit.ToolCall{ID: "t1", Name: "lookup", Args: []byte(`{"order":"A-17"}`)}
	return []kit.Message{
		kit.User("Hi, I own a Dusty Max and my order number is A-17."),
		kit.Assistant("Noted."),
		kit.User("Where is my order?"),
		{Role: kit.RoleAssistant, ToolCalls: []kit.ToolCall{call}},
		kit.Results(kit.ToolResult{CallID: "t1", Content: "A-17: left the warehouse, arrives Friday."}),
		kit.Assistant("It arrives Friday."),
		kit.User("Can I charge it overnight?"),
		kit.Assistant("Yes, leaving it on the dock is fine."),
		kit.User("And how often do I rinse the filter, roughly, in a house with two cats?"),
		kit.Assistant("Every two weeks with pets."),
	}
}

// Result records whether each strategy was valid and what the model answered.
type Result struct {
	Name   string
	Kept   int
	Err    error
	Answer string
}

func run(ctx context.Context, w io.Writer, model kit.Model) ([]Result, error) {
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 6})
	m := kit.Limit(model, budget)
	full := append(conversation(), kit.User("What is my order number?"))

	var out []Result
	for _, s := range []struct {
		name string
		msgs []kit.Message
	}{
		{"everything", full},
		{"naive last 7", lastN(full, 7)},
		{"token window", window(full, 80, false)},
		{"window+pinned", window(full, 80, true)},
	} {
		tr.Section("%s: %d messages, ~%d tokens", s.name, len(s.msgs), history.Tokens(s.msgs...))
		r := Result{Name: s.name, Kept: len(s.msgs), Err: history.Valid(s.msgs)}
		if r.Err != nil {
			tr.Log("", "invalid", "%v (not sent)", r.Err)
		} else {
			resp, err := m.Complete(ctx, kit.Request{Agent: "chat", System: "Be brief.", Messages: s.msgs})
			if err != nil {
				return out, err
			}
			if err := resp.Err(); err != nil {
				return out, err
			}
			r.Answer = resp.Message.Text
			tr.Log("", "model", "%s", r.Answer)
		}
		out = append(out, r)
	}
	fmt.Fprintln(w, "\ncost:", budget)
	return out, nil
}
