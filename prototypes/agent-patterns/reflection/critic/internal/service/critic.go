// Package service implements CRITIC: draft, check the draft with tools, then
// revise from what the tools said rather than from the model's own opinion.
package service

import (
	"context"
	"errors"
	"slices"
	"strconv"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/internal/shared"
)

const system = `Verify the draft using the tools; do not trust memory. When done, reply only with JSON:
{"answer": <integer>, "critique": "what was wrong with the draft, or why it holds"}`

type Result struct {
	Draft    string
	Answer   int64
	Critique string
	Turns    int // model turns in the verification loop
	Rejected int // verdicts refused because nothing supported them
}

type Critic struct {
	Model    kit.Model
	Tools    *kit.Registry
	MaxTurns int
}

var ErrUnverified = errors.New("no verdict backed by tool output within the limit")

func (c Critic) Run(ctx context.Context, question string) (Result, error) {
	var res Result
	draft, err := kit.Ask(ctx, c.Model, "draft", "Answer briefly from memory.", question)
	if err != nil {
		return res, err
	}
	res.Draft = draft
	history := []kit.Message{kit.User("Question: " + question + "\nDraft answer: " + draft)}
	var observed []string // successful tool results: the only accepted evidence
	for res.Turns < c.MaxTurns {
		res.Turns++
		resp, err := c.Model.Complete(ctx, kit.Request{Agent: "critic", System: system, Messages: history, Tools: c.Tools.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return res, err
		}
		history = append(history, resp.Message)
		if resp.StopReason == kit.StopToolUse {
			results := c.Tools.ExecuteAll(ctx, resp.Message.ToolCalls)
			for _, r := range results {
				if !r.IsError {
					observed = append(observed, r.Content)
				}
			}
			history = append(history, kit.Results(results...))
			continue
		}
		var v struct {
			Answer   *int64 `json:"answer"`
			Critique string `json:"critique"`
		}
		// A verdict counts only if a tool actually produced that number.
		if shared.ParseJSON(resp.Message.Text, &v) == nil && v.Answer != nil &&
			slices.Contains(observed, strconv.FormatInt(*v.Answer, 10)) {
			res.Answer, res.Critique = *v.Answer, v.Critique
			return res, nil
		}
		res.Rejected++
		history = append(history, kit.User("Rejected: the answer must be a number returned by a tool. Use lookup and calc, then reply with the JSON."))
	}
	return res, ErrUnverified
}
