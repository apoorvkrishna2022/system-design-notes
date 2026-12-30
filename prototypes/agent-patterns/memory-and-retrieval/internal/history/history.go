// Package history holds the rules for cutting a conversation safely.
package history

import (
	"errors"
	"fmt"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Tokens is a rough 4-bytes-per-token estimate, not a real tokenizer.
func Tokens(msgs ...kit.Message) int {
	n := 0
	for _, m := range msgs {
		size := len(m.Text)
		for _, c := range m.ToolCalls {
			size += len(c.Name) + len(c.Args)
		}
		for _, r := range m.ToolResults {
			size += len(r.Content)
		}
		n += size/4 + 1
	}
	return n
}

// Units groups messages that must be kept or dropped together: an assistant
// turn with tool calls and the user turn holding its results.
func Units(msgs []kit.Message) [][]kit.Message {
	var out [][]kit.Message
	for i := 0; i < len(msgs); i++ {
		if len(msgs[i].ToolCalls) > 0 && i+1 < len(msgs) && len(msgs[i+1].ToolResults) > 0 {
			out = append(out, msgs[i:i+2])
			i++
			continue
		}
		out = append(out, msgs[i:i+1])
	}
	return out
}

// Valid reports a tool result whose call was cut away (the API rejects that).
func Valid(msgs []kit.Message) error {
	calls := map[string]bool{}
	for _, m := range msgs {
		for _, c := range m.ToolCalls {
			calls[c.ID] = true
		}
		for _, r := range m.ToolResults {
			if !calls[r.CallID] {
				return fmt.Errorf("orphan tool result %q: its call was trimmed off", r.CallID)
			}
		}
	}
	if len(msgs) == 0 {
		return errors.New("empty history")
	}
	return nil
}
