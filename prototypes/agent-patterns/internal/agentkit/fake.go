package agentkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
)

// Step produces one scripted reply. It sees the request, so a script can react
// to what the program actually sent, for example echo a real tool result.
type Step func(req Request) (*Response, error)

// ErrScriptExhausted means the program called the fake more often than scripted.
var ErrScriptExhausted = errors.New("fake model: script exhausted")

// Fake is a scripted stand-in for a model. It is deterministic and free, and it
// shows control flow only: it has no intelligence. Safe for concurrent use.
//
// Each request takes the next step queued for req.Agent. An agent with no queue
// of its own shares the queue given to NewFake. Concurrent patterns should give
// each goroutine its own Agent name, or the order of replies is a race.
type Fake struct {
	mu       sync.Mutex
	queues   map[string][]Step // "" is the shared queue
	fallback Step
	calls    []Request
	ids      map[string]int
}

// NewFake scripts the shared queue.
func NewFake(steps ...Step) *Fake {
	return &Fake{queues: map[string][]Step{"": slices.Clone(steps)}, ids: map[string]int{}}
}

// On appends steps to one agent's private queue.
func (f *Fake) On(agent string, steps ...Step) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queues[agent] = append(f.queues[agent], steps...)
	return f
}

// Default sets the step used once a queue is empty. Handy for showing a model
// stuck in a loop.
func (f *Fake) Default(s Step) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fallback = s
	return f
}

// Calls returns every request received, for tests to assert on.
func (f *Fake) Calls() []Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

// Complete implements Model.
func (f *Fake) Complete(ctx context.Context, req Request) (*Response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Copy the slices: the caller keeps appending to its history.
	req.Messages = slices.Clone(req.Messages)
	req.Tools = slices.Clone(req.Tools)

	f.mu.Lock()
	f.calls = append(f.calls, req)
	key := req.Agent
	if _, ok := f.queues[key]; !ok {
		key = ""
	}
	step := f.fallback
	if q := f.queues[key]; len(q) > 0 {
		step, f.queues[key] = q[0], q[1:]
	}
	f.mu.Unlock()

	if step == nil {
		return nil, fmt.Errorf("%w (agent %q)", ErrScriptExhausted, req.Agent)
	}
	resp, err := step(req) // outside the lock, so a step may block or call back
	if err != nil {
		return nil, err
	}
	out := *resp
	out.Message.ToolCalls = slices.Clone(resp.Message.ToolCalls)

	f.mu.Lock()
	for i := range out.Message.ToolCalls {
		if out.Message.ToolCalls[i].ID == "" {
			f.ids[req.Agent]++ // numbered per agent, so concurrency cannot reorder IDs
			out.Message.ToolCalls[i].ID = fmt.Sprintf("call_%s%d", prefix(req.Agent), f.ids[req.Agent])
		}
	}
	f.mu.Unlock()

	out.Model = "scripted-fake"
	if out.Usage == (Usage{}) {
		out.Usage = estimateUsage(req, out.Message)
	}
	return &out, nil
}

func prefix(agent string) string {
	if agent == "" {
		return ""
	}
	return agent + "_"
}

// estimateUsage is a rough 4-bytes-per-token guess so that budgets and cost
// printouts do something offline. It is NOT how real tokenizers count.
func estimateUsage(req Request, reply Message) Usage {
	in := len(req.System)
	for _, m := range req.Messages {
		in += size(m)
	}
	for _, t := range req.Tools {
		b, _ := json.Marshal(t.Schema)
		in += len(t.Name) + len(t.Description) + len(b)
	}
	return Usage{InputTokens: in/4 + 1, OutputTokens: size(reply)/4 + 1}
}

func size(m Message) int {
	n := len(m.Text)
	for _, c := range m.ToolCalls {
		n += len(c.Name) + len(c.Args)
	}
	for _, r := range m.ToolResults {
		n += len(r.Content)
	}
	return n
}

func reply(stop StopReason, text string, calls []ToolCall) Step {
	return func(Request) (*Response, error) {
		return &Response{
			Message:    Message{Role: RoleAssistant, Text: text, ToolCalls: calls},
			StopReason: stop,
		}, nil
	}
}

// Say replies with text and ends the turn.
func Say(text string) Step { return reply(StopEndTurn, text, nil) }

// CallTools replies by requesting tools.
func CallTools(calls ...ToolCall) Step { return reply(StopToolUse, "", calls) }

// SayAndCall replies with some text followed by tool requests.
func SayAndCall(text string, calls ...ToolCall) Step { return reply(StopToolUse, text, calls) }

// StopWith scripts an unusual ending, such as StopMaxTokens or StopRefusal.
func StopWith(reason StopReason, text string) Step { return reply(reason, text, nil) }

// Fail scripts a transport or API error.
func Fail(err error) Step {
	return func(Request) (*Response, error) { return nil, err }
}

// NewCall builds a tool call for a script. A string or json.RawMessage is used
// verbatim (to script malformed arguments); anything else is JSON encoded.
func NewCall(name string, args any) ToolCall {
	switch a := args.(type) {
	case string:
		return ToolCall{Name: name, Args: json.RawMessage(a)}
	case json.RawMessage:
		return ToolCall{Name: name, Args: a}
	}
	b, err := json.Marshal(args)
	if err != nil {
		panic(fmt.Sprintf("agentkit.NewCall(%s): %v", name, err))
	}
	return ToolCall{Name: name, Args: b}
}
