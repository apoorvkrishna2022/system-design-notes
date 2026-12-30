// Package service runs conversations and grades them.
package service

import (
	"context"
	"encoding/json"
	"fmt"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/domain"
	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/repository"
)

// Limits on the conversation and on tool rounds inside one agent turn.
const (
	MaxTurns      = 8
	maxToolRounds = 3
)

// Tools gives the agent its only way to change anything.
func Tools(repo repository.Bookings) *kit.Registry {
	return kit.NewRegistry(kit.Tool{
		ToolDef: kit.ToolDef{Name: "book_table", Description: "Book a table.", Schema: kit.Object(map[string]kit.Schema{
			"day": kit.Enum("weekday", days...), "time": kit.String("HH:MM"), "party": kit.String("number of people"),
			"seating": kit.Enum("where", "indoor", "outdoor")}, domain.Slots...)},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var f domain.Facts
			if err := json.Unmarshal(raw, &f); err != nil {
				return "", err
			}
			repo.Add(f)
			return "confirmed", nil
		},
	})
}

// Converse alternates user and agent until the user stops or MaxTurns passes.
// ended is false when the limit cut the conversation off.
func Converse(ctx context.Context, agent kit.Model, user User, tools *kit.Registry) (turns []domain.Turn, ended bool, err error) {
	var history []kit.Message
	for range MaxTurns {
		said, err := user.Next(ctx, turns)
		if err != nil {
			return turns, false, fmt.Errorf("user simulator: %w", err)
		}
		if said == "" {
			return turns, true, nil
		}
		turns = append(turns, domain.Turn{FromUser: true, Text: said})
		history = append(history, kit.User(said))
		reply := ""
		for range maxToolRounds {
			resp, err := agent.Complete(ctx, kit.Request{Agent: "agent", System: "Collect day, time, party size and seating, then book. Never guess.", Messages: history, Tools: tools.Defs()})
			if err == nil {
				err = resp.Err()
			}
			if err != nil {
				return turns, false, err
			}
			history = append(history, resp.Message)
			if resp.StopReason != kit.StopToolUse {
				reply = resp.Message.Text
				break
			}
			history = append(history, kit.Results(tools.ExecuteAll(ctx, resp.Message.ToolCalls)...))
		}
		if reply == "" {
			return turns, false, fmt.Errorf("agent gave no reply within %d tool rounds", maxToolRounds)
		}
		turns = append(turns, domain.Turn{Text: reply})
	}
	return turns, false, nil
}
