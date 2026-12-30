package minilang

import (
	"fmt"
	"strconv"
)

// maxNesting stops "((((((..." from overflowing the Go stack while parsing.
const maxNesting = 64

// Program is a parsed set of functions.
type Program struct {
	funcs map[string]*function
}

type function struct {
	params []string
	body   []stmt
}

type stmt struct {
	kind      string // "let", "if", "while", "return"
	name      string // let target
	expr      *expr
	body, alt []stmt
}

type expr struct {
	op   string // "num", "var", "call", "neg", "not" or a binary operator
	num  int64
	name string
	args []*expr
}

type parser struct {
	toks  []token
	pos   int
	depth int
}

// Parse turns source text into a Program or a syntax error.
func Parse(src string) (*Program, error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	prog := &Program{funcs: map[string]*function{}}
	for p.peek().kind != "eof" {
		if err := p.expect("func"); err != nil {
			return nil, err
		}
		name, err := p.ident()
		if err != nil {
			return nil, err
		}
		if _, dup := prog.funcs[name]; dup {
			return nil, fmt.Errorf("function %q defined twice", name)
		}
		f := &function{}
		if err := p.expect("("); err != nil {
			return nil, err
		}
		for !p.accept(")") {
			param, err := p.ident()
			if err != nil {
				return nil, err
			}
			f.params = append(f.params, param)
			p.accept(",")
		}
		if f.body, err = p.block(); err != nil {
			return nil, err
		}
		prog.funcs[name] = f
	}
	return prog, nil
}

func (p *parser) peek() token { return p.toks[p.pos] }

func (p *parser) next() token {
	t := p.toks[p.pos]
	if t.kind != "eof" {
		p.pos++
	}
	return t
}

func (p *parser) accept(text string) bool {
	if p.peek().kind != "eof" && p.peek().text == text {
		p.pos++
		return true
	}
	return false
}

func (p *parser) expect(text string) error {
	if !p.accept(text) {
		return fmt.Errorf("line %d: expected %q, got %q", p.peek().line, text, p.peek().text)
	}
	return nil
}

func (p *parser) ident() (string, error) {
	t := p.next()
	if t.kind != "id" {
		return "", fmt.Errorf("line %d: expected a name, got %q", t.line, t.text)
	}
	return t.text, nil
}

func (p *parser) enter() error {
	p.depth++
	if p.depth > maxNesting {
		return fmt.Errorf("line %d: nesting deeper than %d", p.peek().line, maxNesting)
	}
	return nil
}

func (p *parser) block() ([]stmt, error) {
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer func() { p.depth-- }()
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	var out []stmt
	for !p.accept("}") {
		s, err := p.statement()
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (p *parser) statement() (s stmt, err error) {
	switch {
	case p.accept("return"):
		s.kind = "return"
		s.expr, err = p.expression(0)
	case p.accept("if"):
		s.kind = "if"
		if s.expr, err = p.expression(0); err != nil {
			return s, err
		}
		if s.body, err = p.block(); err != nil {
			return s, err
		}
		if p.accept("else") {
			s.alt, err = p.block()
		}
	case p.accept("while"):
		s.kind = "while"
		if s.expr, err = p.expression(0); err != nil {
			return s, err
		}
		s.body, err = p.block()
	default:
		s.kind = "let"
		if s.name, err = p.ident(); err != nil {
			return s, err
		}
		if err = p.expect("="); err != nil {
			return s, err
		}
		s.expr, err = p.expression(0)
	}
	return s, err
}

// levels lists binary operators from loosest to tightest binding. Parsing one
// level by recursing into the next is what gives "1+2*3" its usual meaning.
var levels = [][]string{
	{"||"}, {"&&"}, {"==", "!="}, {"<", "<=", ">", ">="}, {"+", "-"}, {"*", "/", "%"},
}

func (p *parser) expression(level int) (*expr, error) {
	if level == len(levels) {
		return p.unary()
	}
	left, err := p.expression(level + 1)
	if err != nil {
		return nil, err
	}
	for {
		op := ""
		for _, candidate := range levels[level] {
			if p.accept(candidate) {
				op = candidate
				break
			}
		}
		if op == "" {
			return left, nil
		}
		right, err := p.expression(level + 1)
		if err != nil {
			return nil, err
		}
		left = &expr{op: op, args: []*expr{left, right}}
	}
}

func (p *parser) unary() (*expr, error) {
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer func() { p.depth-- }()
	switch {
	case p.accept("-"):
		x, err := p.unary()
		return &expr{op: "neg", args: []*expr{x}}, err
	case p.accept("!"):
		x, err := p.unary()
		return &expr{op: "not", args: []*expr{x}}, err
	case p.accept("("):
		x, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		return x, p.expect(")")
	}
	t := p.next()
	switch t.kind {
	case "num":
		n, err := strconv.ParseInt(t.text, 10, 64)
		return &expr{op: "num", num: n}, err
	case "id":
		if !p.accept("(") {
			return &expr{op: "var", name: t.text}, nil
		}
		call := &expr{op: "call", name: t.text}
		for !p.accept(")") {
			a, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			call.args = append(call.args, a)
			p.accept(",")
		}
		return call, nil
	}
	return nil, fmt.Errorf("line %d: unexpected %q", t.line, t.text)
}
