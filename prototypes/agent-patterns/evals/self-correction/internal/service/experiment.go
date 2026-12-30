// Package service runs the paired experiment: every arm starts from the same
// first answer, so any difference is caused by the revision step alone.
package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"prototypes/agent-patterns/evals/self-correction/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// MaxRevisions bounds the loop in every arm.
const MaxRevisions = 2

// ParseList reads "3 1 2" or "[3, 1, 2]". Anything else is an error.
func ParseList(s string) ([]int, error) {
	fields := strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(" ,[]\n\t", r) })
	if len(fields) == 0 || len(fields) > 100 {
		return nil, errors.New("want between 1 and 100 numbers")
	}
	out := make([]int, len(fields))
	for i, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("not a number: %.20q", f)
		}
		out[i] = n
	}
	return out, nil
}

// Correct compares with the gold answer. Only the experimenter (and the oracle
// arm, which is the point of that arm) may call it.
func Correct(p domain.Problem, answer string) bool {
	got, err := ParseList(answer)
	want := slices.Clone(p.Input)
	slices.Sort(want)
	return err == nil && slices.Equal(got, want)
}

// Check is the external verifier. It needs no gold answer: it looks only at the
// answer's order and length. It is deliberately partial, so an answer with a
// changed number gets through.
func Check(p domain.Problem, answer string) (complaint string, ok bool) {
	got, err := ParseList(answer)
	switch {
	case err != nil:
		return err.Error(), false
	case len(got) != len(p.Input):
		return fmt.Sprintf("expected %d numbers, got %d", len(p.Input), len(got)), false
	case !slices.IsSorted(got):
		return "the list is not in ascending order", false
	}
	return "", true
}

// Prompt is the first question.
func Prompt(p domain.Problem) string {
	parts := make([]string, len(p.Input))
	for i, n := range p.Input {
		parts[i] = strconv.Itoa(n)
	}
	return "Sort ascending, reply with numbers only: " + strings.Join(parts, " ")
}

// The messages each arm sends.
const (
	ReviewMessage = "Review your answer carefully and correct it if needed. Reply with numbers only."
	CheckerPrefix = "A checker rejected your answer: "
	OracleMessage = "Your answer is wrong. Try again. Reply with numbers only."
)

// revision returns the next message, or false to stop.
func revision(f domain.Feedback, p domain.Problem, answer string, round int) (string, bool) {
	switch f {
	case domain.Intrinsic:
		return ReviewMessage, round == 0
	case domain.External:
		complaint, ok := Check(p, answer)
		return CheckerPrefix + complaint, !ok
	case domain.Oracle:
		return OracleMessage, !Correct(p, answer)
	}
	return "", false
}

// Run executes one arm over all problems.
func Run(ctx context.Context, m kit.Model, f domain.Feedback, problems []domain.Problem) ([]domain.Outcome, error) {
	out := make([]domain.Outcome, 0, len(problems))
	for _, p := range problems {
		history := []kit.Message{kit.User(Prompt(p))}
		o := domain.Outcome{ProblemID: p.ID}
		answer := ""
		for round := 0; ; round++ {
			resp, err := m.Complete(ctx, kit.Request{Agent: "solver", Messages: history})
			if err == nil {
				err = resp.Err()
			}
			if err != nil {
				return nil, fmt.Errorf("problem %d: %w", p.ID, err)
			}
			o.Calls++
			answer = resp.Message.Text
			if round == 0 {
				o.FirstRight = Correct(p, answer)
			}
			msg, again := revision(f, p, answer, round)
			if !again || round >= MaxRevisions {
				break
			}
			history = append(history, resp.Message, kit.User(msg))
		}
		o.FinalRight = Correct(p, answer)
		out = append(out, o)
	}
	return out, nil
}

// Summary is the paired analysis of one arm.
type Summary struct {
	N, Before, After int
	Fixed, Broke     int // wrong->right and right->wrong
	Calls            int
	P                float64 // exact McNemar test on Fixed against Broke
}

// Summarise counts the transitions.
func Summarise(os []domain.Outcome) Summary {
	s := Summary{N: len(os)}
	for _, o := range os {
		s.Calls += o.Calls
		if o.FirstRight {
			s.Before++
		}
		if o.FinalRight {
			s.After++
		}
		switch {
		case !o.FirstRight && o.FinalRight:
			s.Fixed++
		case o.FirstRight && !o.FinalRight:
			s.Broke++
		}
	}
	s.P = McNemar(s.Fixed, s.Broke)
	return s
}

// McNemar asks: if revising were a coin toss on the answers it changes, how
// often would the split be at least this lopsided? Only changed answers carry
// information. It is a two-sided binomial test with p = 0.5.
func McNemar(fixed, broke int) float64 {
	n := fixed + broke
	if n == 0 {
		return 1
	}
	tail, choose := 0.0, 1.0 // choose = C(n, k), built up term by term
	for k := 0; k <= min(fixed, broke); k++ {
		tail += choose
		choose = choose * float64(n-k) / float64(k+1)
	}
	return min(1, 2*tail/math.Pow(2, float64(n)))
}
