package main

import (
	"fmt"
	"strconv"
)

// Grammar (lowest precedence first). Each rule is one function below; that is
// all "recursive descent" means.
//
//	expr    = and { "or" and }
//	and     = unary { "and" unary }
//	unary   = "not" unary | primary
//	primary = "(" expr ")" | IDENT op literal
type parser struct {
	toks  []token
	i     int
	depth int
}

const maxDepth = 100 // rules are user input; bound the recursion

func (p *parser) peek() token { return p.toks[p.i] }
func (p *parser) next() token {
	t := p.toks[p.i]
	if t.kind != tEOF {
		p.i++
	}
	return t
}

func (p *parser) accept(text string) bool {
	if t := p.peek(); (t.kind == tIdent || t.kind == tOp) && t.text == text {
		p.i++
		return true
	}
	return false
}

// Parse compiles a rule into a tree once; Eval can then run many times.
func Parse(src string) (Expr, error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	e, err := p.expr()
	if err == nil && p.peek().kind != tEOF {
		err = fmt.Errorf("pos %d: unexpected %q", p.peek().pos, p.peek().text)
	}
	return e, err
}

func (p *parser) expr() (Expr, error) {
	left, err := p.and()
	for err == nil && p.accept("or") {
		var right Expr
		right, err = p.and()
		left = Or{left, right}
	}
	return left, err
}

func (p *parser) and() (Expr, error) {
	left, err := p.unary()
	for err == nil && p.accept("and") {
		var right Expr
		right, err = p.unary()
		left = And{left, right}
	}
	return left, err
}

func (p *parser) unary() (Expr, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxDepth {
		return nil, fmt.Errorf("rule nested too deeply")
	}
	if p.accept("not") {
		e, err := p.unary()
		return Not{e}, err
	}
	if p.accept("(") {
		e, err := p.expr()
		if err == nil && !p.accept(")") {
			err = fmt.Errorf("pos %d: missing )", p.peek().pos)
		}
		return e, err
	}
	field := p.next()
	if field.kind != tIdent {
		return nil, fmt.Errorf("pos %d: expected field name", field.pos)
	}
	op := p.next()
	switch op.text {
	case "==", "!=", ">", ">=", "<", "<=":
	default:
		return nil, fmt.Errorf("pos %d: expected comparison operator", op.pos)
	}
	lit := p.next()
	switch lit.kind {
	case tString:
		return Compare{field.text, op.text, lit.text}, nil
	case tNumber:
		n, err := strconv.Atoi(lit.text)
		return Compare{field.text, op.text, n}, err
	}
	return nil, fmt.Errorf("pos %d: expected a number or 'string'", lit.pos)
}
