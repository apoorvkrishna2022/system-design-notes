// Package service runs a three-agent team and evaluates how it coordinated.
package service

import (
	"context"
	"slices"
	"strings"

	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/domain"
	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// The team.
const (
	Researcher = "researcher"
	Writer     = "writer"
	Checker    = "checker"
)

// MaxTurns stops a team that passes messages for ever.
const MaxTurns = 12

var roles = map[string]string{
	Researcher: "You look up facts and hand them to the writer.",
	Writer:     "You write the release note and send it to the checker.",
	Checker:    "You verify the note. Reply verify pass or verify fail, then done <note> or send it back.",
}

const protocol = " Reply with exactly one command on one line: use <fact name> | send <agent> <text> | " +
	"verify pass | verify fail | done <final text>. Agents: researcher, writer, checker."

// ParseCommand turns one untrusted reply into an event.
func ParseCommand(agent, reply string) domain.Event {
	line, _, _ := strings.Cut(strings.TrimSpace(reply), "\n")
	verb, rest, _ := strings.Cut(line, " ")
	e := domain.Event{Agent: agent, Kind: verb, Text: rest}
	switch {
	case verb == domain.ToolUse && rest != "":
	case verb == domain.Verify && (rest == "pass" || rest == "fail"):
	case verb == domain.Done && rest != "":
	case verb == domain.Message:
		to, text, _ := strings.Cut(rest, " ")
		if _, ok := roles[to]; !ok || to == agent || text == "" {
			return domain.Event{Agent: agent, Kind: domain.Invalid, Text: line}
		}
		e.To, e.Text = to, text
	default:
		return domain.Event{Agent: agent, Kind: domain.Invalid, Text: line}
	}
	return e
}

// Team runs one task. The control rule is simple: an agent keeps the turn until
// it sends a message, which passes the turn to the recipient.
type Team struct {
	Model kit.Model
	Runs  repository.Runs
}

// Run executes the task and logs every event under name.
func (t Team) Run(ctx context.Context, name string, task domain.Task) error {
	history := map[string][]kit.Message{}
	inbox := map[string]string{Researcher: task.Prompt}
	budget := kit.NewBudget(kit.Limits{MaxCalls: MaxTurns})
	model := kit.Limit(t.Model, budget)
	agent, done := Researcher, false
	turn := 1
	for ; turn <= MaxTurns && !done; turn++ {
		history[agent] = append(history[agent], kit.User(inbox[agent]))
		resp, err := model.Complete(ctx, kit.Request{Agent: agent, System: roles[agent] + protocol, Messages: history[agent]})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return err
		}
		history[agent] = append(history[agent], resp.Message)
		e := ParseCommand(agent, resp.Message.Text)
		e.Turn = turn
		t.Runs.Append(name, e)
		switch e.Kind {
		case domain.ToolUse:
			inbox[agent] = "no such fact"
			if i := slices.IndexFunc(task.Facts, func(f domain.Fact) bool { return f.Name == e.Text }); i >= 0 {
				inbox[agent] = e.Text + " = " + task.Facts[i].Value
			}
		case domain.Message:
			inbox[e.To] = "from " + agent + ": " + e.Text
			inbox[agent] = "sent"
			agent = e.To
		case domain.Done:
			done = true
		case domain.Verify:
			inbox[agent] = "recorded"
		default:
			inbox[agent] = "not understood"
		}
	}
	_, usage := budget.Used()
	t.Runs.Finish(name, !done, usage.Total())
	return nil
}
