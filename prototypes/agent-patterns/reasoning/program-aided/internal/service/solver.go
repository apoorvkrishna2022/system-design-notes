// Package service implements program-aided reasoning: the model writes the
// calculation as a program, and the interpreter, not the model, computes it.
package service

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/program-aided/internal/minilang"
	"prototypes/agent-patterns/reasoning/program-aided/internal/repository"
)

// ErrNoProgram means no attempt produced a program that ran.
var ErrNoProgram = errors.New("no program ran successfully")

const system = `Write a program that sets "answer". One "name = expression" per line. ` +
	`Operators + - * /, lists [a, b], functions sum, min, max, price("sku"), qty("sku"). ` +
	`Reply with the program only.`

// Funcs exposes the inventory to programs, on top of the builtins.
func Funcs(inv repository.Inventory) map[string]minilang.Func {
	field := func(get func(repository.Line) float64) minilang.Func {
		return func(args []any) (any, error) {
			if len(args) != 1 {
				return nil, errors.New("expected one product name")
			}
			sku, ok := args[0].(string)
			if !ok {
				return nil, errors.New("product name must be a string")
			}
			line, err := inv.Line(sku)
			if err != nil {
				return nil, err
			}
			return get(line), nil
		}
	}
	out := maps.Clone(minilang.Builtins())
	out["price"] = field(func(l repository.Line) float64 { return l.Price })
	out["qty"] = field(func(l repository.Line) float64 { return l.Qty })
	return out
}

// Result is the computed answer and the program that produced it.
type Result struct {
	Answer   float64
	Program  string
	Attempts int
}

// Solver holds the dependencies.
type Solver struct {
	model kit.Model
	inv   repository.Inventory
	trace *kit.Trace
}

// New builds a solver.
func New(m kit.Model, inv repository.Inventory, tr *kit.Trace) *Solver {
	return &Solver{model: m, inv: inv, trace: tr}
}

// Solve asks for a program and runs it, feeding errors back up to twice. A
// program that runs is not thereby right: only its arithmetic is guaranteed.
func (s *Solver) Solve(ctx context.Context, question string) (Result, error) {
	history := []kit.Message{kit.User(question)}
	for attempt := 1; attempt <= 3; attempt++ {
		resp, err := s.model.Complete(ctx, kit.Request{System: system, Messages: history})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return Result{Attempts: attempt}, err
		}
		program := strings.TrimSpace(resp.Message.Text)
		v, err := minilang.Run(program, Funcs(s.inv))
		if err == nil {
			s.trace.Log("", "run", "answer = %.2f", v)
			return Result{Answer: v, Program: program, Attempts: attempt}, nil
		}
		s.trace.Log("", "run", "failed: %v", err)
		history = append(history, resp.Message, kit.User(fmt.Sprintf("The program failed: %v. Send a corrected program.", err)))
	}
	return Result{Attempts: 3}, ErrNoProgram
}
