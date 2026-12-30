// Package service implements generator-verifier: several generators propose,
// a verifier that is not a model decides, and failures feed the next round.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/generator-verifier/internal/repository"
)

type Search struct {
	Model    kit.Model
	Problems repository.Problems
	Width    int // candidates per round
	Rounds   int
}

var ErrNoSolution = errors.New("no candidate passed verification")

// Run returns a formula only if it passed. Attempts holds one slice per round.
func (s Search) Run(ctx context.Context, id string) (string, [][]Verdict, error) {
	p, err := s.Problems.Get(id)
	if err != nil {
		return "", nil, err
	}
	var attempts [][]Verdict
	var feedback []string
	for range s.Rounds {
		prompt := fmt.Sprintf("%s\nExamples: %v\nReply with one integer expression in n using + - * / %% ( ).", p.Spec, p.Public)
		if len(feedback) > 0 {
			prompt += "\nRejected so far:\n" + strings.Join(feedback, "\n")
		}
		replies := make([]string, s.Width)
		errs := make([]error, s.Width)
		var wg sync.WaitGroup
		for i := range s.Width {
			wg.Add(1)
			go func() {
				defer wg.Done()
				replies[i], errs[i] = kit.Ask(ctx, s.Model, fmt.Sprintf("gen-%d", i+1), "Propose a formula.", prompt)
			}()
		}
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			return "", attempts, err
		}
		round := make([]Verdict, s.Width)
		for i, r := range replies {
			round[i] = Verify(p, strings.TrimSpace(r))
		}
		attempts = append(attempts, round)
		for _, v := range round {
			if v.Passed {
				return v.Formula, attempts, nil
			}
			feedback = append(feedback, fmt.Sprintf("%q: %s", v.Formula, v.Reason))
		}
	}
	return "", attempts, ErrNoSolution
}
