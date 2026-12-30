package main

import (
	"fmt"
	"strings"
	"unicode"
)

type kind int

const (
	tEOF kind = iota
	tIdent
	tNumber
	tString
	tOp // == != > >= < <= ( )
)

type token struct {
	kind kind
	text string
	pos  int
}

// lex turns source text into tokens so the parser never looks at raw characters.
func lex(src string) ([]token, error) {
	var out []token
	i := 0
	for i < len(src) {
		c := rune(src[i])
		start := i
		switch {
		case c == ' ':
			i++
			continue
		case unicode.IsLetter(c) || c == '_':
			for i < len(src) && (unicode.IsLetter(rune(src[i])) || unicode.IsDigit(rune(src[i])) || src[i] == '_') {
				i++
			}
			out = append(out, token{tIdent, src[start:i], start})
		case unicode.IsDigit(c):
			for i < len(src) && unicode.IsDigit(rune(src[i])) {
				i++
			}
			out = append(out, token{tNumber, src[start:i], start})
		case c == '\'':
			end := strings.IndexByte(src[i+1:], '\'')
			if end < 0 {
				return nil, fmt.Errorf("pos %d: unterminated string", i)
			}
			out = append(out, token{tString, src[i+1 : i+1+end], start})
			i += end + 2
		case strings.ContainsRune("=!<>()", c):
			i++
			if i < len(src) && src[i] == '=' && c != '(' && c != ')' {
				i++
			}
			op := src[start:i]
			if op == "=" || op == "!" {
				return nil, fmt.Errorf("pos %d: unknown operator %q", start, op)
			}
			out = append(out, token{tOp, op, start})
		default:
			return nil, fmt.Errorf("pos %d: unexpected %q", i, c)
		}
	}
	return append(out, token{kind: tEOF, pos: len(src)}), nil
}
