// Package agent is the plain tool-use loop that the multi-agent patterns share.
// It is deliberately small: what makes each pattern different is how agents are
// wired together, and that code lives in the pattern's own folder.
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// ErrTooManySteps means an agent kept calling tools without answering.
var ErrTooManySteps = errors.New("agent: too many steps")

// Agent is a name, a system prompt and the tools it may use.
type Agent struct {
	Name     string
	System   string
	Tools    *kit.Registry // nil means no tools
	MaxSteps int           // model calls per task, default 6
}

// Run gives the agent a task in a fresh context and returns its final text.
func Run(ctx context.Context, m kit.Model, a Agent, task string) (string, error) {
	tools := a.Tools
	if tools == nil {
		tools = kit.NewRegistry()
	}
	steps := a.MaxSteps
	if steps <= 0 {
		steps = 6
	}
	history := []kit.Message{kit.User(task)}
	for range steps {
		resp, err := m.Complete(ctx, kit.Request{Agent: a.Name, System: a.System, Messages: history, Tools: tools.Defs()})
		if err != nil {
			return "", fmt.Errorf("%s: %w", a.Name, err)
		}
		if err := resp.Err(); err != nil {
			return "", fmt.Errorf("%s: %w", a.Name, err)
		}
		history = append(history, resp.Message)
		if len(resp.Message.ToolCalls) == 0 {
			return resp.Message.Text, nil
		}
		history = append(history, kit.Results(tools.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	return "", fmt.Errorf("%s: %w (%d)", a.Name, ErrTooManySteps, steps)
}

// Decode parses a model's JSON answer. The text is untrusted: it must match the
// schema (unknown fields rejected) before it is unmarshalled. A surrounding
// markdown code fence, which real models often add, is removed.
func Decode[T any](text string, schema kit.Schema) (T, error) {
	var v T
	s := strings.TrimSpace(text)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(strings.TrimPrefix(s, "```json"), "```")
		s = strings.TrimSpace(strings.TrimSuffix(s, "```"))
	}
	if err := schema.Validate([]byte(s)); err != nil {
		return v, err
	}
	err := json.Unmarshal([]byte(s), &v)
	return v, err
}
