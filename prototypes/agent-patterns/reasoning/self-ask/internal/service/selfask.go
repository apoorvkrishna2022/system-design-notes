// Package service implements self-ask: the model writes follow-up questions in
// a fixed text format, and the program (not the model) answers them.
package service

import (
	"context"
	"errors"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/self-ask/internal/repository"
)

const (
	followUp = "Follow up:"
	interim  = "Intermediate answer:"
	final    = "So the final answer is:"

	system = "Break the question into follow-ups. Write one line \"Follow up: <question>\" and stop; " +
		"you will be given \"Intermediate answer:\". When done write \"So the final answer is: <answer>\"."
)

var (
	// ErrMaxFollowUps means too many follow-ups were asked.
	ErrMaxFollowUps = errors.New("too many follow-up questions")
	// ErrFormat means the reply had neither a follow-up nor a final answer.
	ErrFormat = errors.New("reply does not follow the self-ask format")
)

// Result is the answer and the chain that led to it.
type Result struct {
	Answer    string
	FollowUps []string
}

// Agent runs the protocol.
type Agent struct {
	model  kit.Model
	search repository.Search
	trace  *kit.Trace
	Max    int
}

// New builds an agent.
func New(m kit.Model, s repository.Search, tr *kit.Trace) *Agent {
	return &Agent{model: m, search: s, trace: tr, Max: 5}
}

// next returns the first protocol line of a reply. Everything after it is
// thrown away: a model often carries on and invents the intermediate answer.
func next(text string) (kind, value string, discarded bool) {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		for _, k := range []string{followUp, final} {
			if rest, ok := strings.CutPrefix(line, k); ok {
				return k, strings.TrimSpace(rest), strings.TrimSpace(strings.Join(lines[i+1:], "")) != ""
			}
		}
	}
	return "", "", false
}

// Ask alternates between the model's follow-ups and the search's answers.
func (a *Agent) Ask(ctx context.Context, question string) (Result, error) {
	var res Result
	transcript := "Question: " + question
	for {
		text, err := kit.Ask(ctx, a.model, "", system, transcript)
		if err != nil {
			return res, err
		}
		kind, value, discarded := next(text)
		if discarded {
			a.trace.Log("", "guard", "discarded text the model wrote after its %q line", kind)
		}
		switch kind {
		case final:
			res.Answer = value
			return res, nil
		case followUp:
			if len(res.FollowUps) == a.Max {
				return res, ErrMaxFollowUps
			}
			res.FollowUps = append(res.FollowUps, value)
			answer, err := a.search.Lookup(value)
			if err != nil {
				answer = "No result. Try a simpler or differently worded question."
			}
			a.trace.Log("", "search", "%s", answer)
			transcript += "\n" + followUp + " " + value + "\n" + interim + " " + answer
		default:
			return res, ErrFormat
		}
	}
}
