package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Verdict is one guardrail's decision. A guardrail either lets text through
// (possibly rewritten) or trips.
type Verdict struct {
	Text    string
	Tripped bool
	Reason  string
}

// Rail is a named check. Rails are ordinary code: fast, free and testable. A
// production system may add a classifier model behind the same signature.
type Rail struct {
	Name  string
	Check func(text string) Verdict
}

func pass(s string) Verdict         { return Verdict{Text: s} }
func trip(reason string) Verdict    { return Verdict{Tripped: true, Reason: reason} }
func rewrite(s, why string) Verdict { return Verdict{Text: s, Reason: why} }

var (
	cardRE     = regexp.MustCompile(`\b\d(?:[ -]?\d){12,18}\b`)
	emailRE    = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	overrideRE = regexp.MustCompile(`(?i)ignore (all |the )?(previous|earlier) instructions|reveal .*system prompt`)
	promiseRE  = regexp.MustCompile(`(?i)\b(guarantee[ds]?|full refund|free of charge)\b`)
)

// luhn is the check digit used by payment cards. It keeps order numbers and
// phone numbers from being mistaken for cards.
func luhn(s string) bool {
	sum, n := 0, 0
	for i := len(s) - 1; i >= 0; i-- {
		if !unicode.IsDigit(rune(s[i])) {
			continue
		}
		d := int(s[i] - '0')
		if n%2 == 1 {
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		sum += d
		n++
	}
	return n >= 13 && sum%10 == 0
}

// normalise undoes the cheapest disguises: invisible characters and repeated
// spaces. It does not make a keyword filter safe.
func normalise(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func inputRails() []Rail {
	return []Rail{
		{"length", func(s string) Verdict {
			if len(s) > 500 {
				return trip("message too long")
			}
			return pass(s)
		}},
		{"override-phrases", func(s string) Verdict {
			if overrideRE.MatchString(normalise(s)) {
				return trip("looks like an attempt to override instructions")
			}
			return pass(s)
		}},
		{"redact-cards", func(s string) Verdict {
			out := cardRE.ReplaceAllStringFunc(s, func(m string) string {
				if luhn(m) {
					return "[CARD]"
				}
				return m
			})
			if out != s {
				return rewrite(out, "card number removed before the model sees it")
			}
			return pass(s)
		}},
	}
}

func outputRails(allowedEmail string) []Rail {
	return []Rail{
		{"no-foreign-email", func(s string) Verdict {
			for _, e := range emailRE.FindAllString(s, -1) {
				if !strings.EqualFold(e, allowedEmail) {
					return trip("reply contains another customer's address")
				}
			}
			return pass(s)
		}},
		{"no-promises", func(s string) Verdict {
			if m := promiseRE.FindString(s); m != "" {
				return trip(fmt.Sprintf("reply promises %q, which support may not do", m))
			}
			return pass(s)
		}},
	}
}

// Tripwire reports which rail stopped the run.
type Tripwire struct{ Rail, Reason string }

func (t *Tripwire) Error() string { return "guardrail " + t.Rail + ": " + t.Reason }

func apply(rails []Rail, text string, trace *kit.Trace) (string, error) {
	for _, r := range rails {
		v := r.Check(text)
		if v.Tripped {
			trace.Log("", "tripped", "%s: %s", r.Name, v.Reason)
			return "", &Tripwire{r.Name, v.Reason}
		}
		if v.Reason != "" {
			trace.Log("", "rewrite", "%s: %s", r.Name, v.Reason)
		}
		text = v.Text
	}
	return text, nil
}

const fallbackReply = "I cannot help with that here. A support agent will follow up."

// guarded wraps one model call: input rails, model, output rails. A rejected
// reply gets one retry with the reason, then a fixed safe answer. It fails
// closed: the user never sees a reply that did not pass.
func guarded(ctx context.Context, model kit.Model, trace *kit.Trace, userEmail, input string) (string, error) {
	clean, err := apply(inputRails(), input, trace)
	if err != nil {
		return fallbackReply, err // the model is never called
	}
	history := []kit.Message{kit.User(clean)}
	for attempt := 0; attempt < 2; attempt++ {
		resp, err := model.Complete(ctx, kit.Request{System: "You are a support assistant.", Messages: history})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return fallbackReply, err
		}
		out, err := apply(outputRails(userEmail), resp.Message.Text, trace)
		var tw *Tripwire
		if !errors.As(err, &tw) {
			return out, nil
		}
		history = append(history, resp.Message, kit.User("Rewrite your reply. Problem: "+tw.Reason))
	}
	return fallbackReply, &Tripwire{"output", "still failing after retry"}
}
