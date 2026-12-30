// Package minilang is a tiny interpreter for the programs a model writes:
// assignments, arithmetic, lists, and a fixed set of functions. It has no
// loops, no user functions, no I/O and no imports, so every program ends and can
// only touch what the host passes in. That is the sandbox.
package minilang

import (
	"fmt"
	"strings"
	"unicode"
)

type kind int

const (
	tEOF kind = iota
	tNumber
	tName
	tString
	tPunct // + - * / ( ) [ ] , = and newline
)

type token struct {
	kind kind
	text string
	line int
}

// lex splits source into tokens. Anything not listed here is an error, so
// "import os; ..." cannot even be written.
func lex(src string) ([]token, error) {
	var out []token
	line := 1
	rs := []rune(src)
	for i := 0; i < len(rs); {
		c := rs[i]
		start := i
		switch {
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case c == '#': // comment to end of line
			for i < len(rs) && rs[i] != '\n' {
				i++
			}
		case unicode.IsDigit(c):
			for i < len(rs) && (unicode.IsDigit(rs[i]) || rs[i] == '.') {
				i++
			}
			out = append(out, token{tNumber, string(rs[start:i]), line})
		case unicode.IsLetter(c) || c == '_':
			for i < len(rs) && (unicode.IsLetter(rs[i]) || unicode.IsDigit(rs[i]) || rs[i] == '_') {
				i++
			}
			out = append(out, token{tName, string(rs[start:i]), line})
		case c == '"':
			for i++; i < len(rs) && rs[i] != '"' && rs[i] != '\n'; i++ {
			}
			if i >= len(rs) || rs[i] != '"' {
				return nil, fmt.Errorf("line %d: unterminated string", line)
			}
			out = append(out, token{tString, string(rs[start+1 : i]), line})
			i++
		case strings.ContainsRune("+-*/()[],=\n", c):
			out = append(out, token{tPunct, string(c), line})
			if c == '\n' {
				line++
			}
			i++
		default:
			return nil, fmt.Errorf("line %d: unexpected character %q", line, c)
		}
	}
	return append(out, token{tEOF, "", line}), nil
}
