// Package service implements plain reflection: write, criticise, revise.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/internal/shared"
)

const (
	writerPrompt = "You write short, accurate answers. Reply with the text only."
	criticPrompt = `You review a draft against the task. Reply only with JSON: {"approved": bool, "issues": ["..."]}`
)

// StopCause says why the loop ended. Only Approved means the critic was happy,
// and even that does not mean the text is correct.
type StopCause string

const (
	Approved  StopCause = "approved"
	Stalled   StopCause = "stalled: the revision did not change the draft"
	MaxRounds StopCause = "round limit reached without approval"
)

type Result struct {
	Draft      string
	Rounds     int // critiques asked for
	Unreadable int // critiques that could not be parsed
	Stop       StopCause
}

type verdict struct {
	Approved bool     `json:"approved"`
	Issues   []string `json:"issues"`
}

type Reflector struct {
	Model     kit.Model
	MaxRounds int
}

func (r Reflector) Run(ctx context.Context, task string) (Result, error) {
	draft, err := kit.Ask(ctx, r.Model, "writer", writerPrompt, task)
	res := Result{Draft: draft, Stop: MaxRounds}
	if err != nil {
		return res, err
	}
	for res.Rounds < r.MaxRounds {
		res.Rounds++
		reply, err := kit.Ask(ctx, r.Model, "critic", criticPrompt,
			fmt.Sprintf("Task: %s\nDraft:\n%s", task, res.Draft))
		if err != nil {
			return res, err
		}
		var v verdict
		if err := shared.ParseJSON(reply, &v); errors.Is(err, shared.ErrBadReply) {
			res.Unreadable++ // never treat noise as approval
			continue
		}
		if v.Approved && len(v.Issues) == 0 {
			res.Stop = Approved
			return res, nil
		}
		if res.Rounds == r.MaxRounds {
			break // a revision nobody would review is not worth a call
		}
		revised, err := kit.Ask(ctx, r.Model, "writer", writerPrompt, fmt.Sprintf(
			"Task: %s\nDraft:\n%s\nFix these review issues:\n- %s", task, res.Draft, strings.Join(v.Issues, "\n- ")))
		if err != nil {
			return res, err
		}
		if strings.TrimSpace(revised) == strings.TrimSpace(res.Draft) {
			res.Stop = Stalled
			return res, nil
		}
		res.Draft = revised
	}
	return res, nil
}
