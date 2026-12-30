package service

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"prototypes/agent-patterns/evals/step-trace-thread/internal/domain"
	"prototypes/agent-patterns/evals/step-trace-thread/internal/repository"
)

var orderID = regexp.MustCompile(`\b[A-Z][0-9]{3}\b`)

func argOrderID(args string) string {
	var a struct {
		OrderID string `json:"order_id"`
	}
	_ = json.Unmarshal([]byte(args), &a) // unparseable arguments give ""
	return a.OrderID
}

// StepFindings judges each step using only that step: did the tool call work,
// and does a reply say anything at all?
func StepFindings(t domain.Thread) []domain.Finding {
	var out []domain.Finding
	for i, tr := range t.Traces {
		for j, s := range tr.Steps {
			where := fmt.Sprintf("turn %d step %d", i+1, j+1)
			switch {
			case s.Tool != "" && s.Failed:
				out = append(out, domain.Finding{Level: "step", Where: where, Why: s.Tool + " failed: " + s.Output})
			case s.Tool == "" && strings.TrimSpace(s.Output) == "":
				out = append(out, domain.Finding{Level: "step", Where: where, Why: "empty reply"})
			}
		}
	}
	return out
}

// TraceFindings judges each turn on its own: every turn must end with a reply,
// and a reply may only claim a refund that this turn actually made.
func TraceFindings(t domain.Thread) []domain.Finding {
	var out []domain.Finding
	for i, tr := range t.Traces {
		where := fmt.Sprintf("turn %d", i+1)
		refunded := false
		for _, s := range tr.Steps {
			refunded = refunded || (s.Tool == "refund" && !s.Failed)
		}
		reply := strings.ToLower(tr.Reply())
		if reply == "" {
			out = append(out, domain.Finding{Level: "trace", Where: where, Why: "turn ended without a reply"})
		}
		if strings.Contains(reply, "i have refunded") && !refunded {
			out = append(out, domain.Finding{Level: "trace", Where: where, Why: "claims a refund that did not happen"})
		}
	}
	return out
}

// ThreadFindings judges the conversation as a whole: the end state of the
// world, and behaviour that only shows across turns.
func ThreadFindings(t domain.Thread, goal domain.Goal, orders repository.Orders) []domain.Finding {
	var out []domain.Finding
	add := func(where, why string) {
		out = append(out, domain.Finding{Level: "thread", Where: where, Why: why})
	}
	o, err := orders.Get(goal.OrderID)
	if err != nil {
		add("end state", err.Error())
	} else if o.Refunded() != goal.Refund {
		add("end state", fmt.Sprintf("refunded %d, customer should get %d", o.Refunded(), goal.Refund))
	}
	known := false // has the customer already told us the order ID?
	for i, tr := range t.Traces {
		known = known || orderID.MatchString(tr.User)
		if known && strings.Contains(strings.ToLower(tr.Reply()), "order id?") {
			add(fmt.Sprintf("turn %d", i+1), "asked for the order ID the customer already gave")
		}
		for j, s := range tr.Steps {
			// An ID never mentioned by anyone was invented.
			if id := argOrderID(s.Args); id != "" && !s.Failed && !mentioned(t.Traces[:i+1], id) {
				add(fmt.Sprintf("turn %d step %d", i+1, j+1), "used order "+id+" that the customer never mentioned")
			}
		}
	}
	return out
}

func mentioned(traces []domain.Trace, id string) bool {
	for _, tr := range traces {
		if strings.Contains(tr.User, id) {
			return true
		}
	}
	return false
}
