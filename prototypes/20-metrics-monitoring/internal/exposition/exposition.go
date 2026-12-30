// Package exposition reads and writes the text format scraped from /metrics
// (also used as the push line protocol):
//
//	cpu_load{host="web-1",region="us"} 0.42
//
// Lines starting with # are comments. It is plain text on purpose: you can
// debug a target with curl, one of the advantages of the pull model.
package exposition

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"prototypes/20-metrics-monitoring/internal/domain"
)

// Scanner is a minimal hand-written tokenizer, shared with the query parser.
type Scanner struct {
	S   string
	Pos int
}

func (s *Scanner) Space() {
	for s.Pos < len(s.S) && (s.S[s.Pos] == ' ' || s.S[s.Pos] == '\t') {
		s.Pos++
	}
}

// Eat consumes tok if it comes next.
func (s *Scanner) Eat(tok string) bool {
	s.Space()
	if strings.HasPrefix(s.S[s.Pos:], tok) {
		s.Pos += len(tok)
		return true
	}
	return false
}

// Ident consumes a name such as a metric or label name.
func (s *Scanner) Ident() string {
	s.Space()
	start := s.Pos
	for s.Pos < len(s.S) {
		c := s.S[s.Pos]
		letter := c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if !letter && !(c >= '0' && c <= '9' && s.Pos > start) {
			break
		}
		s.Pos++
	}
	return s.S[start:s.Pos]
}

func (s *Scanner) quoted() (string, error) {
	s.Space()
	q, err := strconv.QuotedPrefix(s.S[s.Pos:])
	if err != nil || q[0] != '"' {
		return "", fmt.Errorf("expected a quoted string at column %d", s.Pos)
	}
	s.Pos += len(q)
	return strconv.Unquote(q)
}

// Matchers parses `{a="x",b!="y"}`; the braces are optional.
func (s *Scanner) Matchers() (out []domain.Matcher, err error) {
	if !s.Eat("{") {
		return nil, nil
	}
	for !s.Eat("}") {
		m := domain.Matcher{Name: s.Ident()}
		switch {
		case s.Eat("!="):
			m.Negate = true
		case !s.Eat("="):
			return nil, errors.New("expected = or != in {...}")
		}
		if m.Value, err = s.quoted(); err != nil {
			return nil, err
		}
		out = append(out, m)
		if !s.Eat(",") {
			if !s.Eat("}") {
				return nil, errors.New("expected , or }")
			}
			break
		}
	}
	return out, nil
}

// ParseLine turns one line into labels and a value.
func ParseLine(line string) (domain.Labels, float64, error) {
	s := &Scanner{S: strings.TrimSpace(line)}
	name := s.Ident()
	if name == "" {
		return nil, 0, fmt.Errorf("bad metric line %q", line)
	}
	ms, err := s.Matchers()
	if err != nil {
		return nil, 0, err
	}
	l := domain.Labels{domain.NameLabel: name}
	for _, m := range ms {
		if m.Negate || m.Name == "" || m.Name == domain.NameLabel {
			return nil, 0, fmt.Errorf("bad label in %q", line)
		}
		l[m.Name] = m.Value
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s.S[s.Pos:]), 64)
	return l, v, err
}

// Format is what a target's client library serves on /metrics. Keys are full
// series such as `jobs{status="ok"}`.
func Format(values map[string]float64) string {
	lines := make([]string, 0, len(values))
	for k, v := range values {
		lines = append(lines, k+" "+strconv.FormatFloat(v, 'g', -1, 64))
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n") + "\n"
}
