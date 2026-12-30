package service

import (
	"context"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/domain"
)

// User plays the human. An empty reply ends the conversation.
type User interface {
	Next(ctx context.Context, turns []domain.Turn) (string, error)
}

// Phrase is how the simulated user states one fact.
func Phrase(slot, value string) string {
	switch slot {
	case "day":
		return "On " + value + "."
	case "time":
		return "At " + value + "."
	case "party":
		return "For " + value + " people."
	}
	return "An " + value + " table, please."
}

// RuleUser is a free, deterministic simulator: it reveals one fact only when
// the agent asks for it. It states its seating wish up front, once.
type RuleUser struct{ Goal domain.Facts }

// Next implements User.
func (u RuleUser) Next(_ context.Context, turns []domain.Turn) (string, error) {
	if len(turns) == 0 {
		return "I'd like to book a table. " + Phrase("seating", u.Goal["seating"]), nil
	}
	ask := strings.ToLower(turns[len(turns)-1].Text)
	if strings.HasPrefix(ask, "booked") {
		return "", nil
	}
	for _, slot := range domain.Slots {
		if strings.Contains(ask, slot) {
			return Phrase(slot, u.Goal[slot]), nil
		}
	}
	return "Can you book it?", nil
}

// ModelUser lets a model play the human, which gives more varied wording and
// new failure modes: it can drift from its goal.
type ModelUser struct {
	Model kit.Model
	Goal  domain.Facts
}

// Next implements User. The agent's words are the simulator's "user" turns.
func (u ModelUser) Next(ctx context.Context, turns []domain.Turn) (string, error) {
	history := []kit.Message{kit.User("(Start the conversation.)")}
	for _, t := range turns {
		if t.FromUser {
			history = append(history, kit.Assistant(t.Text))
		} else {
			history = append(history, kit.User(t.Text))
		}
	}
	system := fmt.Sprintf("You play a restaurant customer. Your goal: day=%s time=%s party=%s seating=%s. State only these facts, one short sentence per turn. Reply DONE when the table is booked.",
		u.Goal["day"], u.Goal["time"], u.Goal["party"], u.Goal["seating"])
	resp, err := u.Model.Complete(ctx, kit.Request{Agent: "user", System: system, Messages: history})
	if err == nil {
		err = resp.Err()
	}
	if err != nil {
		return "", err
	}
	if text := strings.TrimSpace(resp.Message.Text); text != "DONE" {
		return text, nil
	}
	return "", nil
}
