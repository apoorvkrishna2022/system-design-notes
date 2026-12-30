// Package minilang is a tiny integer language with a hand-written lexer, parser
// and tree-walking interpreter. It exists so the benchmark can "run code" written
// by an untrusted model without ever executing anything on the host: the language
// has no files, no network, no processes and a hard step budget.
package minilang

import (
	"fmt"
	"strings"
)

// MaxSource bounds the size of a program. Model output is untrusted.
const MaxSource = 4096

type token struct {
	kind string // "num", "id", "op", "eof"
	text string
	line int
}

func lex(src string) ([]token, error) {
	if len(src) > MaxSource {
		return nil, fmt.Errorf("source too large: %d > %d bytes", len(src), MaxSource)
	}
	var out []token
	line := 1
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '\n':
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r' || c == ';':
			i++
		case c == '#': // comment to end of line
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case isDigit(c):
			j := i
			for j < len(src) && isDigit(src[j]) {
				j++
			}
			out = append(out, token{"num", src[i:j], line})
			i = j
		case isAlpha(c):
			j := i
			for j < len(src) && (isAlpha(src[j]) || isDigit(src[j])) {
				j++
			}
			out = append(out, token{"id", src[i:j], line})
			i = j
		default:
			if i+1 < len(src) {
				two := src[i : i+2]
				if two == "==" || two == "!=" || two == "<=" || two == ">=" || two == "&&" || two == "||" {
					out = append(out, token{"op", two, line})
					i += 2
					continue
				}
			}
			if !strings.ContainsRune("+-*/%<>=!(){},", rune(c)) {
				return nil, fmt.Errorf("line %d: unexpected character %q", line, c)
			}
			out = append(out, token{"op", string(c), line})
			i++
		}
	}
	return append(out, token{"eof", "", line}), nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
func isAlpha(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
