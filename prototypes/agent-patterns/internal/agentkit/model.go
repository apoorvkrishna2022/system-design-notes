// Package agentkit is the small shared core of the agent-pattern prototypes:
// one Model interface, a scripted fake, a live Anthropic client, a tool
// registry, a budget and a trace printer. It holds no agent logic: the control
// flow of each pattern lives in that pattern's own folder.
package agentkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// Model is the only thing a pattern knows about an LLM. A call is stateless:
// the request carries the whole conversation every time, which is why an
// "agent" is just a loop that keeps appending to a []Message.
type Model interface {
	Complete(ctx context.Context, req Request) (*Response, error)
}

// Role says who wrote a message.
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message is one turn. A user turn carries Text and/or ToolResults; an
// assistant turn carries Text and/or ToolCalls.
type Message struct {
	Role        Role
	Text        string
	ToolCalls   []ToolCall
	ToolResults []ToolResult
	// Raw is the provider's own content array for an assistant turn. When set,
	// the live client replays it byte for byte instead of rebuilding the turn
	// from Text and ToolCalls, because the API expects blocks such as thinking
	// to come back unchanged. To edit an assistant turn, set Raw to nil.
	Raw json.RawMessage
}

// ToolCall is the model asking the program to run a tool. The model only asks;
// the program decides whether to run it. Args is untrusted input.
type ToolCall struct {
	ID   string
	Name string
	Args json.RawMessage
}

// ToolResult answers the ToolCall with the same ID.
type ToolResult struct {
	CallID  string
	Content string
	IsError bool
}

// User builds a user turn.
func User(text string) Message { return Message{Role: RoleUser, Text: text} }

// Assistant builds an assistant turn (for hand-written history).
func Assistant(text string) Message { return Message{Role: RoleAssistant, Text: text} }

// Results builds the user turn that answers tool calls. Put the results for all
// calls of one assistant turn into a single message.
func Results(results ...ToolResult) Message {
	return Message{Role: RoleUser, ToolResults: results}
}

// Request is one model call.
type Request struct {
	// Agent labels who is asking ("planner", "critic"). It is never sent to the
	// API: the trace prints it and the fake uses it to pick a script.
	Agent    string
	System   string
	Messages []Message
	Tools    []ToolDef
	// MaxTokens caps this one reply. Zero means the client's default.
	MaxTokens int
	// Effort is "low", "medium", "high", "xhigh" or "max". Empty means default.
	Effort string
}

// StopReason says why the model stopped writing.
type StopReason string

const (
	StopEndTurn         StopReason = "end_turn"
	StopToolUse         StopReason = "tool_use"
	StopSequence        StopReason = "stop_sequence"
	StopMaxTokens       StopReason = "max_tokens"
	StopRefusal         StopReason = "refusal"
	StopContextExceeded StopReason = "model_context_window_exceeded"
)

// Usage counts tokens, the unit that cost and context limits are measured in.
type Usage struct {
	InputTokens         int
	OutputTokens        int
	CacheReadTokens     int
	CacheCreationTokens int
}

// Total is every token the call processed.
func (u Usage) Total() int {
	return u.InputTokens + u.OutputTokens + u.CacheReadTokens + u.CacheCreationTokens
}

// Add returns the sum of two usages.
func (u Usage) Add(v Usage) Usage {
	return Usage{
		InputTokens:         u.InputTokens + v.InputTokens,
		OutputTokens:        u.OutputTokens + v.OutputTokens,
		CacheReadTokens:     u.CacheReadTokens + v.CacheReadTokens,
		CacheCreationTokens: u.CacheCreationTokens + v.CacheCreationTokens,
	}
}

// Response is the model's reply. Append Message to the history to continue.
type Response struct {
	Message    Message
	StopReason StopReason
	Usage      Usage
	// Model is the model that actually answered (a fallback may differ).
	Model string
	// RefusalCategory is set only for some refusals, and may be empty.
	RefusalCategory string
}

var (
	// ErrRefusal means the model declined. Do not use the reply.
	ErrRefusal = errors.New("model refused")
	// ErrTruncated means the reply was cut off; a tool call in it may be
	// incomplete, so do not run it.
	ErrTruncated = errors.New("reply truncated")
	// ErrBadStop means a stop reason this code does not know how to continue.
	ErrBadStop = errors.New("unexpected stop reason")
)

// Err reports whether the reply is safe to act on. Check it before reading
// Text or running ToolCalls.
func (r *Response) Err() error {
	switch r.StopReason {
	case StopEndTurn, StopToolUse, StopSequence:
		return nil
	case StopRefusal:
		if r.RefusalCategory != "" {
			return fmt.Errorf("%w (category %s)", ErrRefusal, r.RefusalCategory)
		}
		return ErrRefusal
	case StopMaxTokens, StopContextExceeded:
		return fmt.Errorf("%w: %s", ErrTruncated, r.StopReason)
	}
	return fmt.Errorf("%w: %q", ErrBadStop, r.StopReason)
}

// Ask is the one-shot case: one prompt in, checked text out.
func Ask(ctx context.Context, m Model, agent, system, prompt string) (string, error) {
	resp, err := m.Complete(ctx, Request{Agent: agent, System: system, Messages: []Message{User(prompt)}})
	if err != nil {
		return "", err
	}
	if err := resp.Err(); err != nil {
		return "", err
	}
	return resp.Message.Text, nil
}
