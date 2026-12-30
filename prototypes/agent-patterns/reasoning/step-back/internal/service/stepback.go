// Package service implements step-back prompting: first ask which general
// principle governs the question, then answer with that principle in context.
package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/step-back/internal/domain"
	"prototypes/agent-patterns/reasoning/step-back/internal/repository"
)

// ErrNoPrinciple means no applicable principle was named in time.
var ErrNoPrinciple = errors.New("no applicable principle")

var factorRe = regexp.MustCompile(`(?m)^Factor:\s*([0-9]+(\.[0-9]+)?)\s*$`)

// Result is the answer plus the principle used.
type Result struct {
	Principle string
	Factor    float64
	// Consistent means Factor equals what the chosen principle gives.
	Consistent bool
}

// Reasoner holds the dependencies.
type Reasoner struct {
	model      kit.Model
	principles repository.Principles
	trace      *kit.Trace
}

// New builds a reasoner.
func New(m kit.Model, p repository.Principles, tr *kit.Trace) *Reasoner {
	return &Reasoner{model: m, principles: p, trace: tr}
}

func parseFactor(text string) (float64, error) {
	m := factorRe.FindStringSubmatch(text)
	if m == nil {
		return 0, errors.New(`no "Factor: x" line`)
	}
	return strconv.ParseFloat(m[1], 64)
}

// Direct answers without stepping back.
func (r *Reasoner) Direct(ctx context.Context, q domain.Question) (Result, error) {
	text, err := kit.Ask(ctx, r.model, "direct", `Reply "Factor: x", new pressure over old.`, q.Text)
	if err != nil {
		return Result{}, err
	}
	f, err := parseFactor(text)
	return Result{Factor: f}, err
}

// StepBack abstracts first, checks the abstraction, then applies it.
func (r *Reasoner) StepBack(ctx context.Context, q domain.Question) (Result, error) {
	p, err := r.abstract(ctx, q)
	if err != nil {
		return Result{}, err
	}
	system := fmt.Sprintf("Use this principle: %s. Reply \"Factor: x\", new pressure over old.", p.Relation)
	text, err := kit.Ask(ctx, r.model, "apply", system, q.Text)
	if err != nil {
		return Result{}, err
	}
	f, err := parseFactor(text)
	if err != nil {
		return Result{}, err
	}
	return Result{Principle: p.Name, Factor: f, Consistent: math.Abs(f-p.Factor(q)) < 1e-9}, nil
}

// abstract asks the higher-level question, at most three times.
func (r *Reasoner) abstract(ctx context.Context, q domain.Question) (domain.Principle, error) {
	system := "Step back: which general principle governs this question? Reply \"Principle: <name>\". Names: " +
		strings.Join(r.principles.Names(), ", ")
	history := []kit.Message{kit.User(q.Text)}
	for range 3 {
		resp, err := r.model.Complete(ctx, kit.Request{Agent: "abstract", System: system, Messages: history})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return domain.Principle{}, err
		}
		name, _ := strings.CutPrefix(strings.TrimSpace(resp.Message.Text), "Principle:")
		p, err := r.principles.Get(name)
		var complaint string
		if err != nil {
			complaint = "That is not a known principle."
		} else if v := p.AppliesTo(q); v != "" {
			complaint = fmt.Sprintf("%s assumes %s is constant, but the question changes it.", p.Name, v)
		} else {
			return p, nil
		}
		r.trace.Log("", "check", "%s", complaint)
		history = append(history, resp.Message, kit.User(complaint+" Choose again."))
	}
	return domain.Principle{}, ErrNoPrinciple
}
