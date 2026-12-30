package interp

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Func is a host function. Values are int, string, bool, []any and
// map[string]any.
type Func func(ctx context.Context, args []any) (any, error)

// ErrLimit means the program used up its step or memory allowance.
var ErrLimit = errors.New("limit exceeded")

const maxValue = 10_000 // bytes in a string, and in all printed output

type machine struct {
	ctx   context.Context
	funcs map[string]Func
	vars  map[string]any
	out   strings.Builder
	steps int
}

// Run executes a program. maxSteps bounds the work, so loops always end. The
// output printed before an error is returned too.
func Run(ctx context.Context, src string, funcs map[string]Func, maxSteps int) (string, error) {
	prog, err := parse(src)
	if err != nil {
		return "", fmt.Errorf("syntax: %w", err)
	}
	m := &machine{ctx: ctx, funcs: funcs, vars: map[string]any{}, steps: maxSteps}
	err = m.block(prog)
	return m.out.String(), err
}

func (m *machine) block(stmts []*node) error {
	for _, s := range stmts {
		if _, err := m.eval(s); err != nil {
			return err
		}
	}
	return nil
}

func (m *machine) eval(n *node) (any, error) {
	if m.steps--; m.steps < 0 {
		return nil, fmt.Errorf("%w: too many steps", ErrLimit)
	}
	if err := m.ctx.Err(); err != nil {
		return nil, err
	}
	switch n.op {
	case "int":
		return n.num, nil
	case "str":
		return n.name, nil
	case "var":
		v, ok := m.vars[n.name]
		if !ok {
			return nil, fmt.Errorf("undefined variable %s", n.name)
		}
		return v, nil
	}
	if n.op == "while" {
		for {
			c, err := m.eval(n.args[0])
			if err != nil || c != true {
				return nil, err
			}
			if err := m.block(n.body); err != nil {
				return nil, err
			}
		}
	}
	args := make([]any, len(n.args))
	for i, a := range n.args {
		v, err := m.eval(a)
		if err != nil {
			return nil, err
		}
		args[i] = v
	}
	switch n.op {
	case "=":
		m.vars[n.name] = args[0]
		return nil, nil
	case "if":
		if args[0] == true {
			return nil, m.block(n.body)
		}
		return nil, nil
	case "for":
		list, ok := args[0].([]any)
		if !ok {
			return nil, errors.New("for needs a list")
		}
		for _, v := range list {
			m.vars[n.name] = v
			if m.steps--; m.steps < 0 {
				return nil, fmt.Errorf("%w: too many steps", ErrLimit)
			}
			if err := m.block(n.body); err != nil {
				return nil, err
			}
		}
		return nil, nil
	case "field":
		rec, ok := args[0].(map[string]any)
		if v, found := rec[n.name]; ok && found {
			return v, nil
		}
		return nil, fmt.Errorf("no field %q", n.name)
	case "call":
		return m.call(n.name, args)
	}
	return binary(n.op, args[0], args[1])
}

func (m *machine) call(name string, args []any) (any, error) {
	if name == "print" {
		line := fmt.Sprintln(args...)
		if m.out.Len()+len(line) > maxValue {
			return nil, fmt.Errorf("%w: output too large", ErrLimit)
		}
		m.out.WriteString(line)
		return nil, nil
	}
	f, ok := m.funcs[name]
	if !ok {
		return nil, fmt.Errorf("unknown function %s", name)
	}
	v, err := f(m.ctx, args)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return v, nil
}

func binary(op string, a, b any) (any, error) {
	if x, ok := a.(string); ok {
		if y, ok := b.(string); ok {
			switch op {
			case "+":
				if len(x)+len(y) > maxValue {
					return nil, fmt.Errorf("%w: string too large", ErrLimit)
				}
				return x + y, nil
			case "==":
				return x == y, nil
			}
		}
	}
	x, ok1 := a.(int)
	y, ok2 := b.(int)
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("cannot apply %s to %T and %T", op, a, b)
	}
	switch op {
	case "+":
		return x + y, nil
	case "-":
		return x - y, nil
	case "*":
		return x * y, nil
	case ">":
		return x > y, nil
	case "<":
		return x < y, nil
	}
	return x == y, nil
}
