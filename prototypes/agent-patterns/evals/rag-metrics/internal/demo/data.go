package demo

import (
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/rag-metrics/internal/domain"
)

// A made-up shop help centre. "ship-old" is deliberately out of date.
var chunks = []domain.Chunk{
	{ID: "returns", Text: "Items can be returned within 30 days of delivery. Refunds go to the original payment method."},
	{ID: "promo", Text: "Gift card, gift card, gift card! Every gift card design is here. Buy a gift card for a birthday, a gift card for a holiday, or a gift card for a friend today."},
	{ID: "gift-expiry", Text: "A gift card expires 12 months after purchase."},
	{ID: "ship-old", Text: "Express shipping takes 1 business day."},
	{ID: "warranty", Text: "Electronics carry a one year warranty."},
}

var cases = []domain.Case{
	{ID: "returns", Question: "How many days do I have to return an item?", RelevantIDs: []string{"returns"},
		ReferenceClaims: []string{"Items can be returned within 30 days of delivery"}},
	{ID: "gift", Question: "When does a gift card expire?", RelevantIDs: []string{"gift-expiry"},
		ReferenceClaims: []string{"A gift card expires 12 months after purchase"}},
	{ID: "shipping", Question: "How long does express shipping take?", RelevantIDs: nil,
		ReferenceClaims: []string{"Express shipping takes 2 business days"}},
}

// Scripted answers. The first one contains a wrong number on purpose.
var answers = map[string]string{
	cases[0].Question: "Items can be returned within 60 days of delivery. Refunds go to the original payment method.",
	cases[1].Question: "A gift card expires 12 months after purchase.",
	cases[2].Question: "Express shipping takes 1 business day.",
}

// judgements is the scripted judge's knowledge: which chunk states which claim.
// The verdict still depends on what was really retrieved.
var judgements = map[string]string{
	"Items can be returned within 30 days of delivery": "returns",
	"Refunds go to the original payment method":        "returns",
	"A gift card expires 12 months after purchase":     "gift-expiry",
	"Express shipping takes 1 business day":            "ship-old",
}

// Script builds the offline fake: an answerer and a judge.
func Script() *kit.Fake {
	answer := func(req kit.Request) (*kit.Response, error) {
		_, q, _ := strings.Cut(req.Messages[0].Text, "QUESTION\n")
		if a, ok := answers[q]; ok {
			return kit.Say(a)(req)
		}
		return kit.Say("I do not know.")(req)
	}
	judge := func(req kit.Request) (*kit.Response, error) {
		context, list, _ := strings.Cut(req.Messages[0].Text, "CLAIMS\n")
		var out []string
		for _, line := range strings.Split(strings.TrimSpace(list), "\n") {
			_, claim, _ := strings.Cut(line, ". ")
			id, known := judgements[claim]
			if known && strings.Contains(context, "["+id+"]") {
				out = append(out, "true")
			} else {
				out = append(out, "false") // fail closed
			}
		}
		return kit.Say(`{"supported":[` + strings.Join(out, ",") + `]}`)(req)
	}
	f := kit.NewFake()
	for range 20 {
		f.On("answerer", answer).On("judge", judge)
	}
	return f
}
