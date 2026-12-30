// Package service runs a managed group chat: everyone reads everything, and a
// manager chooses who speaks next.
package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/group-chat/internal/domain"
	"prototypes/agent-patterns/multi-agent/group-chat/internal/repository"
	"prototypes/agent-patterns/multi-agent/internal/agent"
)

// ErrNoConsensus means the turn limit was reached without approval.
var ErrNoConsensus = errors.New("no approval within the turn limit")

// Member is a participant.
type Member struct{ Name, System string }

// Chat is the room.
type Chat struct {
	Model      kit.Model
	Members    []Member
	Approver   string // only this member's APPROVED ends the chat
	Transcript repository.Transcript
	Trace      *kit.Trace
	MaxTurns   int // default 8
}

var pickSchema = kit.Object(map[string]kit.Schema{"speaker": kit.String("member name")}, "speaker")

// Run returns the last thing said before the approval.
func (c Chat) Run(ctx context.Context, topic string) (string, error) {
	turns := c.MaxTurns
	if turns <= 0 {
		turns = 8
	}
	if len(c.Members) < 2 {
		return "", errors.New("a group chat needs at least two members")
	}
	c.Transcript.Append(domain.Turn{Speaker: "user", Text: topic})
	prev := -1
	for range turns {
		i, err := c.next(ctx, prev)
		if err != nil {
			return "", err
		}
		m := c.Members[i]
		text, err := agent.Run(ctx, c.Model, agent.Agent{Name: m.Name, System: m.System}, c.render()+"\nYour turn, "+m.Name+".")
		if err != nil {
			return "", err
		}
		said := c.Transcript.Turns()
		c.Transcript.Append(domain.Turn{Speaker: m.Name, Text: text})
		if m.Name == c.Approver && strings.HasPrefix(strings.TrimSpace(text), "APPROVED") && len(said) > 1 {
			return said[len(said)-1].Text, nil
		}
		prev = i
	}
	return "", ErrNoConsensus
}

// next asks the manager, but never trusts the answer: an unknown name or the
// same speaker twice falls back to round robin, so the chat cannot be captured.
func (c Chat) next(ctx context.Context, prev int) (int, error) {
	names := make([]string, len(c.Members))
	for i, m := range c.Members {
		names[i] = m.Name
	}
	system := `Pick who should speak next from: ` + strings.Join(names, ", ") + `. Reply with JSON only: {"speaker":"..."}`
	text, err := agent.Run(ctx, c.Model, agent.Agent{Name: "manager", System: system}, c.render())
	if err != nil {
		return 0, err
	}
	pick, err := agent.Decode[struct{ Speaker string }](text, pickSchema)
	i := slices.Index(names, pick.Speaker)
	if err == nil && i >= 0 && i != prev {
		return i, nil
	}
	fallback := (prev + 1) % len(c.Members)
	c.Trace.Log("manager", "guard", "invalid or repeated pick %q, using %s", pick.Speaker, names[fallback])
	return fallback, nil
}

func (c Chat) render() string {
	var b strings.Builder
	b.WriteString("Transcript so far:")
	for _, t := range c.Transcript.Turns() {
		fmt.Fprintf(&b, "\n%s: %s", t.Speaker, t.Text)
	}
	return b.String()
}
