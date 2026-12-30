// Chain of Responsibility: the gatekeeping pipeline of a payments API.
package main

import (
	"fmt"
	"strings"
)

var tokens = map[string]bool{"tok_shop": true}

// WITHOUT: every endpoint repeats the checks by hand.
func naiveCharge(r Request) (string, error) {
	if !tokens[r.Token] {
		return "", ErrUnauthorized
	}
	if r.Amount <= 0 {
		return "", ErrInvalid
	}
	return charge(r)
}

// naiveRefund was written later by copy-paste, and the auth check got lost.
func naiveRefund(r Request) (string, error) {
	if r.Amount <= 0 {
		return "", ErrInvalid
	}
	return refund(r)
}

func main() {
	attacker := Request{Token: "stolen-or-garbage", Amount: 5000}
	fmt.Println("== WITHOUT: checks copy-pasted per endpoint ==")
	out, err := naiveCharge(attacker)
	fmt.Printf("charge by attacker: %q err=%v\n", out, err)
	out, err = naiveRefund(attacker)
	fmt.Printf("refund by attacker: %q err=%v   <- security hole\n", out, err)

	fmt.Println("\n== WITH: one chain shared by all endpoints ==")
	var path []string
	links := []Link{
		Trace("auth", &path, Authenticate(tokens)),
		Trace("ratelimit", &path, RateLimit(3)),
		Trace("validate", &path, Validate),
		Trace("fraud", &path, FraudCheck(100_000)),
	}
	// Same link values, so both endpoints share one rate-limit budget.
	chargeAPI, refundAPI := Chain(charge, links...), Chain(refund, links...)
	calls := []struct {
		name string
		h    Handler
		r    Request
	}{
		{"refund by attacker", refundAPI, attacker},
		{"good charge", chargeAPI, Request{"tok_shop", 2500}},
		{"negative amount", chargeAPI, Request{"tok_shop", -1}},
		{"huge amount", chargeAPI, Request{"tok_shop", 999_999}},
		{"4th call", chargeAPI, Request{"tok_shop", 100}},
	}
	for _, c := range calls {
		path = path[:0]
		out, err := c.h(c.r)
		fmt.Printf("%-19s path=%-31s out=%q err=%v\n", c.name, strings.Join(path, ">"), out, err)
	}
}
