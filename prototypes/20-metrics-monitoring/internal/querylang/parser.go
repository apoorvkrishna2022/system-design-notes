// Package querylang parses a tiny query language in the style of PromQL by
// recursive descent. Each grammar rule is one step of Parse.
//
//	query    = expr [ (">" | "<") number ]
//	expr     = agg [ "by" "(" labels ")" ] "(" inner ")" | inner
//	inner    = func "(" selector "[" duration "]" ")" | selector
//	selector = name [ "{" matchers "}" ]
package querylang

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/exposition"
)

var (
	aggs  = []string{"sum", "avg", "max", "min", "count"}
	funcs = []string{"rate", "avg_over_time", "max_over_time"}
)

// Lookback is how far back an instant selector searches for the latest value.
const Lookback = 5 * domain.Minute

func Parse(input string) (q domain.Query, err error) {
	s := &exposition.Scanner{S: input}
	expect := func(tok string) {
		if err == nil && !s.Eat(tok) {
			err = fmt.Errorf("expected %q at column %d of %q", tok, s.Pos, input)
		}
	}
	word := s.Ident()
	if slices.Contains(aggs, word) {
		q.Agg = word
		if s.Eat("by") {
			expect("(")
			for err == nil && !s.Eat(")") {
				label := s.Ident()
				if label == "" {
					return q, errors.New("bad label list after by")
				}
				q.By = append(q.By, label)
				s.Eat(",")
			}
		}
		expect("(")
		word = s.Ident()
	}
	if slices.Contains(funcs, word) {
		q.Func = word
		expect("(")
		word = s.Ident()
	}
	if word == "" {
		return q, errors.New("expected a metric name")
	}
	ms, merr := s.Matchers()
	if merr != nil {
		return q, merr
	}
	q.Matchers = append([]domain.Matcher{{Name: domain.NameLabel, Value: word}}, ms...)
	q.Range = Lookback
	if q.Func != "" {
		expect("[")
		end := strings.IndexByte(s.S[s.Pos:], ']')
		if err != nil || end < 0 {
			return q, errors.New("range functions need [duration]")
		}
		d, derr := time.ParseDuration(s.S[s.Pos : s.Pos+end])
		if derr != nil || d <= 0 {
			return q, fmt.Errorf("bad duration %q", s.S[s.Pos:s.Pos+end])
		}
		q.Range, s.Pos = d.Milliseconds(), s.Pos+end+1
		expect(")")
	}
	if q.Agg != "" {
		expect(")")
	}
	for _, op := range []string{">", "<"} {
		if err == nil && s.Eat(op) {
			q.Op = op
			q.Limit, err = strconv.ParseFloat(strings.TrimSpace(s.S[s.Pos:]), 64)
			s.Pos = len(s.S)
		}
	}
	if s.Space(); err == nil && s.Pos != len(s.S) {
		err = fmt.Errorf("unexpected %q", s.S[s.Pos:])
	}
	return q, err
}
