package main

import "slices"

// Payment is the message being routed.
type Payment struct {
	ID       string
	Method   string // card, upi, bank
	Currency string
	Amount   int64 // minor units (cents, paise)
}

// Rule is data, not code, so it can be loaded from configuration.
// Empty fields match anything.
type Rule struct {
	Name      string `json:"name"`
	Method    string `json:"method"`
	Currency  string `json:"currency"`
	MinAmount int64  `json:"min_amount"`
	To        string `json:"to"`
}

func (r Rule) Matches(p Payment) bool {
	return (r.Method == "" || r.Method == p.Method) &&
		(r.Currency == "" || r.Currency == p.Currency) &&
		p.Amount >= r.MinAmount
}

// Unroutable is where messages go when no rule matches, so none vanish.
const Unroutable = "unroutable"

// Router inspects content and picks exactly one destination: first match wins.
type Router struct{ rules []Rule }

func NewRouter(rules []Rule) *Router { return &Router{slices.Clone(rules)} }

func (r *Router) Route(p Payment) (destination, rule string) {
	for _, x := range r.rules {
		if x.Matches(p) {
			return x.To, x.Name
		}
	}
	return Unroutable, ""
}
