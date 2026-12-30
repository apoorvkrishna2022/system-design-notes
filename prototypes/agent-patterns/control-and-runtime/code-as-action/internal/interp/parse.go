// Package interp is a very small language for model-written actions. It can
// only do what is listed here: no files, no processes, no network, no imports.
// The host decides which functions exist.
//
//	program  = { stmt }
//	stmt     = NAME "=" expr | "for" NAME "in" expr block | "while" expr block
//	         | "if" expr block | expr
//	block    = "{" { stmt } "}"
//	expr     = sum [ (">" | "<" | "==") sum ]
//	sum      = term { ("+" | "-") term }
//	term     = factor { "*" factor }
//	factor   = INT | STRING | NAME | NAME "(" [ expr { "," expr } ] ")"
//	         | "(" expr ")" , then { "." NAME }
package interp

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

const (
	maxSource = 4000
	maxDepth  = 40
)

type node struct {
	op   string // "int", "str", "var", "call", "field", "=", "for", "while", "if", or an operator
	name string
	num  int
	args []*node
	body []*node
}

func lex(src string) ([]string, error) {
	var toks []string
	r := []rune(src)
	for i := 0; i < len(r); {
		c := r[i]
		j := i + 1
		switch {
		case unicode.IsSpace(c):
			i++
			continue
		case c == '"':
			for j < len(r) && r[j] != '"' {
				j++
			}
			if j == len(r) {
				return nil, errors.New("unterminated string")
			}
			j++
		case unicode.IsDigit(c):
			for j < len(r) && unicode.IsDigit(r[j]) {
				j++
			}
		case unicode.IsLetter(c) || c == '_':
			for j < len(r) && (unicode.IsLetter(r[j]) || unicode.IsDigit(r[j]) || r[j] == '_') {
				j++
			}
		case c == '=' && j < len(r) && r[j] == '=':
			j++
		case !strings.ContainsRune("={}()+-*<>,.", c):
			return nil, fmt.Errorf("unexpected character %q", c)
		}
		toks = append(toks, string(r[i:j]))
		i = j
	}
	return toks, nil
}

type parser struct {
	toks  []string
	pos   int
	depth int
}

func (p *parser) peek() string {
	if p.pos < len(p.toks) {
		return p.toks[p.pos]
	}
	return ""
}

func (p *parser) next() string {
	t := p.peek()
	p.pos++
	return t
}

func (p *parser) expect(t string) error {
	if got := p.next(); got != t {
		return fmt.Errorf("expected %q, got %q", t, got)
	}
	return nil
}

func isName(t string) bool {
	return t != "" && (unicode.IsLetter([]rune(t)[0]) || t[0] == '_')
}

func parse(src string) ([]*node, error) {
	if len(src) > maxSource {
		return nil, errors.New("program too long")
	}
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	var prog []*node
	for p.peek() != "" {
		s, err := p.stmt()
		if err != nil {
			return nil, err
		}
		prog = append(prog, s)
	}
	return prog, nil
}

// enter bounds recursion, so deeply nested input cannot blow the stack.
func (p *parser) enter() error {
	if p.depth++; p.depth > maxDepth {
		return errors.New("program nested too deeply")
	}
	return nil
}

func (p *parser) stmt() (*node, error) {
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer func() { p.depth-- }()
	switch t := p.peek(); {
	case t == "for":
		p.next()
		n := &node{op: "for", name: p.next()}
		if !isName(n.name) {
			return nil, errors.New("for needs a variable name")
		}
		if err := p.expect("in"); err != nil {
			return nil, err
		}
		return p.withBody(n)
	case t == "while" || t == "if":
		p.next()
		return p.withBody(&node{op: t})
	case isName(t) && p.pos+1 < len(p.toks) && p.toks[p.pos+1] == "=":
		p.pos += 2
		e, err := p.expr()
		return &node{op: "=", name: t, args: []*node{e}}, err
	}
	return p.expr()
}

func (p *parser) withBody(n *node) (*node, error) {
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	n.args = []*node{e}
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	for p.peek() != "}" {
		if p.peek() == "" {
			return nil, errors.New("missing }")
		}
		s, err := p.stmt()
		if err != nil {
			return nil, err
		}
		n.body = append(n.body, s)
	}
	p.next()
	return n, nil
}

var levels = [][]string{{">", "<", "=="}, {"+", "-"}, {"*"}}

func (p *parser) expr() (*node, error) { return p.binary(0) }

func (p *parser) binary(level int) (*node, error) {
	if level == len(levels) {
		return p.factor()
	}
	left, err := p.binary(level + 1)
	for chain := 0; err == nil; chain++ {
		op := p.peek()
		found := false
		for _, o := range levels[level] {
			found = found || o == op
		}
		if !found {
			break
		}
		if chain >= maxDepth {
			return nil, errors.New("expression too long")
		}
		p.next()
		var right *node
		right, err = p.binary(level + 1)
		left = &node{op: op, args: []*node{left, right}}
	}
	return left, err
}

func (p *parser) factor() (*node, error) {
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer func() { p.depth-- }()
	var n *node
	t := p.next()
	switch {
	case t == "(":
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		n = e
	case strings.HasPrefix(t, `"`):
		n = &node{op: "str", name: t[1 : len(t)-1]}
	case t != "" && unicode.IsDigit([]rune(t)[0]):
		v, err := strconv.Atoi(t)
		if err != nil {
			return nil, fmt.Errorf("bad number %q", t)
		}
		n = &node{op: "int", num: v}
	case isName(t) && p.peek() == "(":
		p.next()
		n = &node{op: "call", name: t}
		for p.peek() != ")" {
			a, err := p.expr()
			if err != nil {
				return nil, err
			}
			n.args = append(n.args, a)
			if p.peek() != "," {
				break
			}
			p.next()
		}
		if err := p.expect(")"); err != nil {
			return nil, err
		}
	case isName(t):
		n = &node{op: "var", name: t}
	default:
		return nil, fmt.Errorf("unexpected %q", t)
	}
	for p.peek() == "." {
		p.next()
		n = &node{op: "field", name: p.next(), args: []*node{n}}
	}
	return n, nil
}
