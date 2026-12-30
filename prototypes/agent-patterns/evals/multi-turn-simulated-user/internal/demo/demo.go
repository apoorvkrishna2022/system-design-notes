// Package demo runs several scripted agents against the simulated users.
package demo

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/domain"
	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/repository"
	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/service"
)

// Goal is hidden from the agent.
var Goal = domain.Facts{"day": "friday", "time": "19:30", "party": "4", "seating": "outdoor"}

// Each question names its slot, which is what RuleUser listens for.
var questions = map[string]string{"day": "What day would you like?", "time": "What time would you like?",
	"party": "What party size should I note?", "seating": "Indoor or outdoor seating?"}

// Policy stands in for an agent model: it reads the conversation and decides.
type Policy struct {
	Name  string
	Ask   []string     // slots it bothers to ask about
	Guess domain.Facts // values it uses instead of what the user said
	Deaf  string       // slot whose answer it never registers
}

// Policies are one good agent and three faulty ones.
var Policies = []Policy{
	{Name: "careful", Ask: domain.Slots},
	{Name: "guesses", Ask: []string{"day", "time"}, Guess: domain.Facts{"party": "2"}},
	{Name: "forgets", Ask: domain.Slots, Guess: domain.Facts{"seating": "indoor"}},
	{Name: "repeats", Ask: domain.Slots, Deaf: "time"},
}

// Step is the policy as a fake model reply.
func (p Policy) Step(req kit.Request) (*kit.Response, error) {
	if last := req.Messages[len(req.Messages)-1]; len(last.ToolResults) > 0 {
		if last.ToolResults[0].IsError {
			return kit.Say("Sorry, I could not book that.")(req)
		}
		return kit.Say("Booked! See you then.")(req)
	}
	var turns []domain.Turn
	for _, m := range req.Messages {
		turns = append(turns, domain.Turn{FromUser: m.Role == kit.RoleUser, Text: m.Text})
	}
	facts := service.Said(turns)
	delete(facts, p.Deaf)
	for _, slot := range domain.Slots {
		if slices.Contains(p.Ask, slot) && facts[slot] == "" {
			return kit.Say(questions[slot])(req)
		}
	}
	for k, v := range p.Guess {
		facts[k] = v
	}
	return kit.CallTools(kit.NewCall("book_table", facts))(req)
}

// drifting is a simulated user that changes the day half way through.
func drifting() *kit.Fake {
	f := kit.NewFake()
	for _, s := range []string{"A table please. An outdoor table.", "On saturday.", "At 19:30.", "For 4 people.", "DONE"} {
		f.On("user", kit.Say(s))
	}
	return f
}

// Trial runs one conversation and grades it.
func Trial(ctx context.Context, agent kit.Model, user service.User) ([]domain.Turn, service.Grade, error) {
	repo := &repository.Memory{}
	turns, ended, err := service.Converse(ctx, agent, user, service.Tools(repo))
	return turns, service.Score(Goal, turns, repo.All(), ended), err
}

// Run prints every conversation and the grade table.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 60})
	var table []string

	type trial struct {
		name   string
		policy Policy
		drift  bool
	}
	trials := []trial{}
	for _, p := range Policies {
		trials = append(trials, trial{name: p.Name, policy: p})
	}
	trials = append(trials, trial{"careful+bad-sim", Policies[0], true})
	if opts.Live {
		trials = []trial{{name: "live-model"}}
	}
	for _, t := range trials {
		tr.Section("trial: %s", t.name)
		m, err := opts.Select(kit.NewFake().Default(t.policy.Step))
		if err != nil {
			return err
		}
		agent := kit.Limit(m, budget)
		var user service.User = service.RuleUser{Goal: Goal}
		if t.drift {
			user = service.ModelUser{Model: kit.Limit(drifting(), budget), Goal: Goal}
		}
		turns, g, err := Trial(ctx, agent, user)
		if err != nil {
			tr.Log("", "failed", "%v", err)
		}
		for _, turn := range turns {
			who := "agent"
			if turn.FromUser {
				who = "user"
			}
			tr.Log("", who, "%s", turn.Text)
		}
		table = append(table, fmt.Sprintf("%-16s %-10v %-8v %5d %7d %-5v %-9v %-5v %s", t.name, g.FirstTurnOK, g.GoalMet, g.Turns, g.Repeats, g.Ended, g.SimValid, g.Pass(), strings.Join(g.Invented, ",")))
	}
	tr.Section("grades")
	fmt.Fprintf(w, "%-16s %-10s %-8s %5s %7s %-5s %-9s %-5s %s\n", "trial", "first-turn", "goal-met", "turns", "repeats", "ended", "sim-valid", "pass", "invented")
	for _, row := range table {
		fmt.Fprintln(w, row)
	}
	if !opts.Live {
		fmt.Fprintln(w, "\nEvery agent passes a first-turn check. Only the whole conversation and its end state separate them.")
		fmt.Fprintln(w, "The bad-sim trial must be discarded and rerun, not counted against the agent.")
		fmt.Fprintln(w, "budget:", budget)
	}
	return nil
}
