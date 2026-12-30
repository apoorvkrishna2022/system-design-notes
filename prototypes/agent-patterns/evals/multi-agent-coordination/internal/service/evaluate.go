package service

import (
	"fmt"
	"strings"

	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/domain"
)

// Score is what the evaluator computes from one log.
type Score struct {
	Outcome    bool // the final text contains every fact
	Milestones int
	OfTotal    int
	Messages   int
	Redundant  int // repeated tool calls and messages
	Verified   string
	Useful     map[string]int // facts each agent first found or first passed on
	Failures   []domain.Failure
}

// knows records which facts each agent has actually been given.
type knows map[string]map[string]bool

func (k knows) learn(agent, fact string) bool {
	if k[agent] == nil {
		k[agent] = map[string]bool{}
	}
	fresh := !k[agent][fact]
	k[agent][fact] = true
	return fresh
}

func contains(text string, f domain.Fact) bool {
	return strings.Contains(strings.ToLower(text), strings.ToLower(f.Value))
}

// Evaluate replays the log and follows each fact from agent to agent.
//
// Milestones per fact: looked up, reached the writer, present in the final
// text. One more milestone for running verification.
func Evaluate(task domain.Task, run domain.Run) Score {
	s := Score{Useful: map[string]int{}, Verified: "no", OfTotal: 3*len(task.Facts) + 1}
	k := knows{}
	found := map[string]bool{}
	seen := map[string]bool{}
	lastMessage := map[string]domain.Event{} // sender -> latest message to the writer
	fail := func(mode, agent, format string, a ...any) {
		s.Failures = append(s.Failures, domain.Failure{Mode: mode, Agent: agent, Detail: fmt.Sprintf(format, a...)})
	}
	final, finalBy := "", ""
	for _, e := range run.Events {
		switch e.Kind {
		case domain.ToolUse:
			for _, f := range task.Facts {
				if f.Name == e.Text {
					k.learn(e.Agent, f.Name)
					if !found[f.Name] {
						found[f.Name] = true
						s.Useful[e.Agent]++
					}
				}
			}
		case domain.Message:
			s.Messages++
			for _, f := range task.Facts {
				if contains(e.Text, f) {
					if !k[e.Agent][f.Name] {
						fail("ungrounded claim", e.Agent, "sent %s=%q without ever receiving it", f.Name, f.Value)
						k.learn(e.Agent, f.Name)
					}
					if k.learn(e.To, f.Name) {
						s.Useful[e.Agent]++
					}
				}
			}
			if e.To == Writer {
				lastMessage[e.Agent] = e
			}
		case domain.Verify:
			s.Verified = e.Text
		case domain.Done:
			final, finalBy = e.Text, e.Agent
		case domain.Invalid:
			fail("FM-1.1 disobey task specification", e.Agent, "unparseable command %q", e.Text)
		}
		if e.Kind == domain.ToolUse || e.Kind == domain.Message {
			id := e.Agent + "|" + e.Kind + "|" + e.To + "|" + e.Text
			if seen[id] {
				s.Redundant++
				fail("FM-1.3 step repetition", e.Agent, "turn %d repeats %s %q", e.Turn, e.Kind, e.Text)
			}
			seen[id] = true
		}
	}

	// Withholding: the sender knew a fact, talked to the writer and the writer
	// still does not have it.
	for _, sender := range []string{Researcher, Checker} {
		if _, talked := lastMessage[sender]; !talked {
			continue
		}
		for _, f := range task.Facts {
			if k[sender][f.Name] && !k[Writer][f.Name] {
				fail("FM-2.4 information withholding", sender, "knew %s but never told the writer", f.Name)
			}
		}
	}

	s.Outcome = final != ""
	for _, f := range task.Facts {
		in := contains(final, f)
		if found[f.Name] {
			s.Milestones++
		}
		if k[Writer][f.Name] {
			s.Milestones++
		}
		if in {
			s.Milestones++
		} else {
			s.Outcome = false
		}
		if final != "" && !in && k[finalBy][f.Name] {
			fail("FM-2.5 ignored other agent's input", finalBy, "was told %s and left it out", f.Name)
		}
		if in && !k[finalBy][f.Name] {
			fail("ungrounded claim", finalBy, "stated %s without ever receiving it", f.Name)
		}
	}
	if s.Verified != "no" {
		s.Milestones++
	}
	switch {
	case run.TurnsOut:
		fail("FM-1.5 unaware of termination conditions", "team", "hit the %d turn limit", MaxTurns)
	case s.Verified == "no":
		fail("FM-3.2 no or incomplete verification", finalBy, "finished without verifying")
	case s.Verified == "pass" && !s.Outcome:
		fail("FM-3.3 incorrect verification", Checker, "passed a note that is missing facts")
	}
	return s
}
