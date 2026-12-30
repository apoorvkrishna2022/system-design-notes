// Package expr is a tiny, safe integer arithmetic interpreter, written by hand
// so that model-written "code" can be run without running code. The grammar:
//
//	sum     = product { ("+" | "-") product }
//	product = unary   { ("*" | "/" | "%") unary }
//	unary   = "-" unary | number | variable | "(" sum ")"
//
// There are no calls, loops or assignments, so evaluation always terminates.
package expr

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	maxLen   = 200
	maxDepth = 40
	limit    = math.MaxInt32 // operands stay here, so int64 products cannot overflow
)

var errRange = errors.New("number out of range")

type parser struct {
	src   string
	pos   int
	depth int
	vars  map[string]int64
}

// Eval computes src using the given variables.
func Eval(src string, vars map[string]int64) (int64, error) {
	if len(src) > maxLen {
		return 0, errors.New("expression too long")
	}
	p := &parser{src: src, vars: vars}
	v, err := p.sum()
	if err == nil && p.peek() != 0 {
		err = fmt.Errorf("unexpected %q at position %d", p.peek(), p.pos)
	}
	return v, err
}

// peek skips blanks and returns the next byte, or 0 at the end.
func (p *parser) peek() byte {
	for p.pos < len(p.src) && p.src[p.pos] == ' ' {
		p.pos++
	}
	if p.pos == len(p.src) {
		return 0
	}
	return p.src[p.pos]
}

func (p *parser) sum() (int64, error) {
	v, err := p.product()
	for err == nil && (p.peek() == '+' || p.peek() == '-') {
		op := p.src[p.pos]
		p.pos++
		var r int64
		if r, err = p.product(); err == nil {
			if op == '-' {
				r = -r
			}
			v, err = check(v + r)
		}
	}
	return v, err
}

func (p *parser) product() (int64, error) {
	v, err := p.unary()
	for err == nil && p.peek() != 0 && strings.IndexByte("*/%", p.peek()) >= 0 {
		op := p.src[p.pos]
		p.pos++
		var r int64
		if r, err = p.unary(); err != nil {
			break
		}
		switch {
		case op == '*':
			v, err = check(v * r)
		case r == 0:
			err = errors.New("division by zero")
		case op == '/':
			v, err = check(v / r)
		default:
			v %= r
		}
	}
	return v, err
}

func (p *parser) unary() (int64, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxDepth {
		return 0, errors.New("expression too deeply nested")
	}
	c := p.peek()
	start := p.pos
	switch {
	case c == '-':
		p.pos++
		v, err := p.unary()
		return -v, err
	case c == '(':
		p.pos++
		v, err := p.sum()
		if err != nil {
			return 0, err
		}
		if p.peek() != ')' {
			return 0, errors.New("missing )")
		}
		p.pos++
		return v, nil
	case isDigit(c):
		for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
			p.pos++
		}
		n, err := strconv.ParseInt(p.src[start:p.pos], 10, 64)
		if err != nil {
			return 0, errRange
		}
		return check(n)
	case isLetter(c):
		for p.pos < len(p.src) && isLetter(p.src[p.pos]) {
			p.pos++
		}
		name := p.src[start:p.pos]
		v, ok := p.vars[name]
		if !ok {
			return 0, fmt.Errorf("unknown name %q", name)
		}
		return check(v)
	}
	return 0, fmt.Errorf("expected a value at position %d", p.pos)
}

func check(v int64) (int64, error) {
	if v > limit || v < -limit {
		return 0, errRange
	}
	return v, nil
}

func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
func isLetter(c byte) bool { return c >= 'a' && c <= 'z' }
