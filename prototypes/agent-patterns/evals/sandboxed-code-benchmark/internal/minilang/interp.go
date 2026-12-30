package minilang

import (
	"errors"
	"fmt"
)

var (
	// ErrBudget means the program ran too long (for example an infinite loop).
	ErrBudget = errors.New("step budget exhausted")
	// ErrDepth means recursion went too deep.
	ErrDepth = errors.New("call depth exceeded")
)

const maxCallDepth = 100

type machine struct {
	prog  *Program
	steps int // remaining budget, shared by every frame
}

// Call runs function name with args. maxSteps bounds the total work: every
// statement and every expression node costs one step, so no input can loop forever.
func (p *Program) Call(name string, args []int64, maxSteps int) (int64, error) {
	m := &machine{prog: p, steps: maxSteps}
	return m.call(name, args, 0)
}

func (m *machine) call(name string, args []int64, depth int) (int64, error) {
	if depth >= maxCallDepth {
		return 0, ErrDepth
	}
	f, ok := m.prog.funcs[name]
	if !ok {
		return 0, fmt.Errorf("undefined function %q", name)
	}
	if len(args) != len(f.params) {
		return 0, fmt.Errorf("%s wants %d arguments, got %d", name, len(f.params), len(args))
	}
	env := map[string]int64{}
	for i, p := range f.params {
		env[p] = args[i]
	}
	v, returned, err := m.run(f.body, env, depth)
	if err == nil && !returned {
		err = fmt.Errorf("%s ended without return", name)
	}
	return v, err
}

func (m *machine) tick() error {
	if m.steps <= 0 {
		return ErrBudget
	}
	m.steps--
	return nil
}

func (m *machine) run(body []stmt, env map[string]int64, depth int) (int64, bool, error) {
	for _, s := range body {
		if err := m.tick(); err != nil {
			return 0, false, err
		}
		switch s.kind {
		case "let", "return":
			v, err := m.eval(s.expr, env, depth)
			if err != nil {
				return 0, false, err
			}
			if s.kind == "return" {
				return v, true, nil
			}
			env[s.name] = v
		case "if":
			c, err := m.eval(s.expr, env, depth)
			if err != nil {
				return 0, false, err
			}
			branch := s.body
			if c == 0 {
				branch = s.alt
			}
			if v, ret, err := m.run(branch, env, depth); err != nil || ret {
				return v, ret, err
			}
		case "while":
			for {
				if err := m.tick(); err != nil {
					return 0, false, err
				}
				c, err := m.eval(s.expr, env, depth)
				if err != nil {
					return 0, false, err
				}
				if c == 0 {
					break
				}
				if v, ret, err := m.run(s.body, env, depth); err != nil || ret {
					return v, ret, err
				}
			}
		}
	}
	return 0, false, nil
}

func (m *machine) eval(e *expr, env map[string]int64, depth int) (int64, error) {
	if err := m.tick(); err != nil {
		return 0, err
	}
	switch e.op {
	case "num":
		return e.num, nil
	case "var":
		v, ok := env[e.name]
		if !ok {
			return 0, fmt.Errorf("undefined variable %q", e.name)
		}
		return v, nil
	}
	vals := make([]int64, len(e.args))
	for i, a := range e.args {
		v, err := m.eval(a, env, depth)
		if err != nil {
			return 0, err
		}
		vals[i] = v
		// Short circuit: skip the right side once the answer is known.
		if i == 0 && e.op == "&&" && v == 0 {
			return 0, nil
		}
		if i == 0 && e.op == "||" && v != 0 {
			return 1, nil
		}
	}
	switch e.op {
	case "call":
		return m.call(e.name, vals, depth+1)
	case "neg":
		return -vals[0], nil
	case "not":
		return truth(vals[0] == 0), nil
	}
	a, b := vals[0], vals[1]
	switch e.op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/", "%":
		if b == 0 {
			return 0, errors.New("division by zero")
		}
		if e.op == "/" {
			return a / b, nil
		}
		return a % b, nil
	case "==":
		return truth(a == b), nil
	case "!=":
		return truth(a != b), nil
	case "<":
		return truth(a < b), nil
	case "<=":
		return truth(a <= b), nil
	case ">":
		return truth(a > b), nil
	case ">=":
		return truth(a >= b), nil
	case "&&", "||":
		return truth(b != 0), nil
	}
	return 0, fmt.Errorf("unknown operator %q", e.op)
}

func truth(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
