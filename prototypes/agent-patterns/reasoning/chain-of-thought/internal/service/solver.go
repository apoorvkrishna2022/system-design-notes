// Package service implements direct prompting and chain-of-thought prompting.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/chain-of-thought/internal/domain"
	"prototypes/agent-patterns/reasoning/chain-of-thought/internal/repository"
)

// ErrUnverified means no attempt produced a chain that passed the checks.
var ErrUnverified = errors.New("no chain passed verification")

// Solver asks the model and checks what comes back.
type Solver struct {
	model       kit.Model
	exemplars   repository.Exemplars
	trace       *kit.Trace
	maxAttempts int
}

// NewSolver injects the dependencies.
func NewSolver(m kit.Model, ex repository.Exemplars, tr *kit.Trace) *Solver {
	return &Solver{model: m, exemplars: ex, trace: tr, maxAttempts: 3}
}

// Direct asks for the answer only: the baseline with nothing to check.
func (s *Solver) Direct(ctx context.Context, question string) (domain.Result, error) {
	text, err := kit.Ask(ctx, s.model, "direct", `Reply with only "Answer: N".`, question)
	if err != nil {
		return domain.Result{}, err
	}
	n, err := parseAnswer(text)
	if err != nil {
		return domain.Result{}, err
	}
	return domain.Result{Answer: n, Attempts: 1}, nil
}

// Chain asks for written steps, verifies them and sends errors back.
func (s *Solver) Chain(ctx context.Context, question string) (domain.Result, error) {
	var sys strings.Builder
	sys.WriteString("Think step by step. Write each calculation as \"Step: a op b = c\" and finish with \"Answer: N\".\n")
	for _, e := range s.exemplars.List(3) {
		fmt.Fprintf(&sys, "\nQ: %s\n%s\n", e.Question, e.Chain)
	}
	history := []kit.Message{kit.User(question)}
	for attempt := 1; attempt <= s.maxAttempts; attempt++ {
		resp, err := s.model.Complete(ctx, kit.Request{Agent: "cot", System: sys.String(), Messages: history})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return domain.Result{Attempts: attempt}, err
		}
		n, bad := CheckChain(resp.Message.Text)
		if bad == nil {
			s.trace.Log("", "check", "every step recomputes and matches the answer")
			return domain.Result{Answer: n, Attempts: attempt, Verified: true}, nil
		}
		s.trace.Log("", "check", "rejected: %v", bad)
		history = append(history, resp.Message, kit.User("Your reasoning failed a check: "+bad.Error()+". Redo it."))
	}
	return domain.Result{Attempts: s.maxAttempts}, ErrUnverified
}
