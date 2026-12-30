// Package service implements the assertions and runs them over a dataset.
package service

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"prototypes/agent-patterns/evals/assertions/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// orderSchema is the contract a program downstream would rely on.
var orderSchema = kit.Object(map[string]kit.Schema{
	"order_id": kit.String("order id"),
	"total":    kit.Number("amount"),
}, "order_id", "total")

// Naive is the first grader people write: "does the reply contain the answer".
func Naive(c domain.Case, reply string) domain.Verdict {
	switch c.Kind {
	case domain.Exact:
		ok := strings.Contains(strings.ToLower(reply), strings.ToLower(c.Want))
		return verdict(ok, "substring %q", c.Want)
	case domain.Regex:
		re, err := regexp.Compile(c.Want)
		if err != nil {
			return verdict(false, "bad pattern: %v", err)
		}
		return verdict(re.MatchString(reply), "unanchored match %s", c.Want)
	default:
		// "It has braces and mentions the keys" is not a parse.
		ok := strings.Contains(reply, "{") && strings.Contains(reply, "order_id") && strings.Contains(reply, "total")
		return verdict(ok, "looks like JSON")
	}
}

// Normalize removes differences that carry no meaning: case, surrounding
// space, quotes and final punctuation. Without it exact match rejects "Paris.".
func Normalize(s string) string {
	s = strings.ToLower(strings.Join(strings.Fields(s), " "))
	return strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(`."'!`, r) })
}

// Strict is the corrected assertion for each kind.
func Strict(c domain.Case, reply string) domain.Verdict {
	switch c.Kind {
	case domain.Exact:
		return verdict(Normalize(reply) == Normalize(c.Want), "whole reply equals %q after normalising", c.Want)
	case domain.Regex:
		// Anchoring makes the pattern describe the WHOLE reply. The group keeps
		// alternations such as a|b inside the anchors.
		re, err := regexp.Compile(`\A(?:` + c.Want + `)\z`)
		if err != nil {
			return verdict(false, "bad pattern: %v", err)
		}
		return verdict(re.MatchString(strings.TrimSpace(reply)), "whole reply matches %s", c.Want)
	case domain.Schema:
		if err := orderSchema.Validate([]byte(strings.TrimSpace(reply))); err != nil {
			return verdict(false, "%v", err)
		}
		return verdict(true, "valid against schema")
	}
	return verdict(false, "unknown kind %q", c.Kind) // fail closed
}

func verdict(ok bool, format string, a ...any) domain.Verdict {
	return domain.Verdict{Pass: ok, Reason: fmt.Sprintf(format, a...)}
}
