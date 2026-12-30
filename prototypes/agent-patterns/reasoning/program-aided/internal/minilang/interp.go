package minilang

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// Limits on untrusted programs.
const (
	maxSource = 2000
	maxDepth  = 30
	maxList   = 100
)

// Func is a function the host exposes to programs. Values are float64, string
// or []float64.
type Func func(args []any) (any, error)

// Run parses and evaluates src line by line and returns the variable "answer".
// Parsing and evaluation happen in one pass: with no loops or branches there is
// no need to build a syntax tree first.
func Run(src string, funcs map[string]Func) (float64, error) {
	if len(src) > maxSource {
		return 0, errors.New("program too long")
	}
	toks, err := lex(src)
	if err != nil {
		return 0, err
	}
	p := &parser{toks: toks, vars: map[string]any{}, funcs: funcs}
	for p.peek().kind != tEOF {
		if p.accept("\n") {
			continue
		}
		if err := p.statement(); err != nil {
			return 0, fmt.Errorf("line %d: %w", p.peek().line, err)
		}
	}
	v, ok := p.vars["answer"].(float64)
	if !ok {
		return 0, errors.New(`program did not set a number named "answer"`)
	}
	return v, nil
}

type parser struct {
	toks  []token
	pos   int
	depth int
	vars  map[string]any
	funcs map[string]Func
}

func (p *parser) peek() token { return p.toks[p.pos] }

func (p *parser) next() token {
	t := p.toks[p.pos]
	if t.kind != tEOF {
		p.pos++
	}
	return t
}

func (p *parser) accept(punct string) bool {
	if t := p.peek(); t.kind == tPunct && t.text == punct {
		p.pos++
		return true
	}
	return false
}

// statement := name "=" expr
func (p *parser) statement() error {
	name := p.next()
	if name.kind != tName || !p.accept("=") {
		return errors.New("expected: name = expression")
	}
	v, err := p.sum()
	if err != nil {
		return err
	}
	if !p.accept("\n") && p.peek().kind != tEOF {
		return fmt.Errorf("unexpected %q", p.peek().text)
	}
	p.vars[name.text] = v
	return nil
}

// sum := product (("+"|"-") product)*  -- lowest precedence
func (p *parser) sum() (any, error) { return p.binary(p.product, "+", "-") }

// product := unary (("*"|"/") unary)*
func (p *parser) product() (any, error) { return p.binary(p.unary, "*", "/") }

func (p *parser) binary(operand func() (any, error), ops ...string) (any, error) {
	left, err := operand()
	for err == nil {
		op := ""
		for _, o := range ops {
			if p.accept(o) {
				op = o
				break
			}
		}
		if op == "" {
			break
		}
		var right any
		if right, err = operand(); err == nil {
			left, err = arithmetic(op, left, right)
		}
	}
	return left, err
}

func arithmetic(op string, l, r any) (any, error) {
	a, ok1 := l.(float64)
	b, ok2 := r.(float64)
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("%q needs two numbers", op)
	}
	var v float64
	switch op {
	case "+":
		v = a + b
	case "-":
		v = a - b
	case "*":
		v = a * b
	case "/":
		if b == 0 {
			return nil, errors.New("division by zero")
		}
		v = a / b
	}
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return nil, errors.New("number out of range")
	}
	return v, nil
}

// unary := "-" unary | number | string | list | "(" sum ")" | name | name "(" args ")"
func (p *parser) unary() (any, error) {
	if p.depth++; p.depth > maxDepth {
		return nil, errors.New("expression nested too deeply")
	}
	defer func() { p.depth-- }()

	if p.accept("-") {
		v, err := p.unary()
		if err != nil {
			return nil, err
		}
		return arithmetic("-", 0.0, v)
	}
	if p.accept("(") {
		v, err := p.sum()
		if err == nil && !p.accept(")") {
			err = errors.New(`missing ")"`)
		}
		return v, err
	}
	if p.accept("[") {
		items, err := p.list("]")
		if err != nil {
			return nil, err
		}
		nums := make([]float64, len(items))
		for i, it := range items {
			n, ok := it.(float64)
			if !ok {
				return nil, errors.New("lists hold numbers only")
			}
			nums[i] = n
		}
		return nums, nil
	}
	switch t := p.next(); t.kind {
	case tNumber:
		return strconv.ParseFloat(t.text, 64)
	case tString:
		return t.text, nil
	case tName:
		if !p.accept("(") {
			if v, ok := p.vars[t.text]; ok {
				return v, nil
			}
			return nil, fmt.Errorf("undefined variable %q", t.text)
		}
		f, ok := p.funcs[t.text]
		if !ok {
			return nil, fmt.Errorf("unknown function %q", t.text)
		}
		args, err := p.list(")")
		if err != nil {
			return nil, err
		}
		return f(args)
	default:
		return nil, fmt.Errorf("unexpected %q", t.text)
	}
}

// list parses comma-separated expressions up to the closing token.
func (p *parser) list(closing string) ([]any, error) {
	var out []any
	if p.accept(closing) {
		return out, nil
	}
	for {
		v, err := p.sum()
		if err != nil {
			return nil, err
		}
		if out = append(out, v); len(out) > maxList {
			return nil, errors.New("list too long")
		}
		if p.accept(closing) {
			return out, nil
		}
		if !p.accept(",") {
			return nil, fmt.Errorf("expected , or %s", closing)
		}
	}
}
