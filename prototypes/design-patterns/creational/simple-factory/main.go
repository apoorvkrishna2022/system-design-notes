// Command simple-factory shows one function that owns the decision
// "which concrete payment gateway do I build for this method?".
package main

import (
	"errors"
	"fmt"
	"strings"
)

// Gateway is all that checkout and refund need to know about a payment rail.
type Gateway interface {
	Charge(paise int64) string
	Refund(paise int64) string
}

type card struct{ feeBps int64 }
type upi struct{}
type wallet struct{ provider string }

func (c card) Charge(p int64) string {
	return fmt.Sprintf("card: charged %d (fee %d)", p, p*c.feeBps/10000)
}
func (c card) Refund(p int64) string   { return fmt.Sprintf("card: refunded %d", p) }
func (upi) Charge(p int64) string      { return fmt.Sprintf("upi: collected %d", p) }
func (upi) Refund(p int64) string      { return fmt.Sprintf("upi: reversed %d", p) }
func (w wallet) Charge(p int64) string { return fmt.Sprintf("wallet(%s): debited %d", w.provider, p) }
func (w wallet) Refund(p int64) string { return fmt.Sprintf("wallet(%s): credited %d", w.provider, p) }

// ErrUnknownMethod is returned instead of a nil Gateway.
var ErrUnknownMethod = errors.New("unknown payment method")

// NewGateway is the simple factory: the ONLY place that maps a method name to
// a concrete type and its configuration. Adding a rail changes this function.
func NewGateway(method string) (Gateway, error) {
	switch strings.ToLower(method) {
	case "card":
		return card{feeBps: 200}, nil
	case "upi":
		return upi{}, nil
	case "wallet":
		return wallet{provider: "demo-pay"}, nil
	}
	return nil, fmt.Errorf("%w: %q", ErrUnknownMethod, method)
}

// ---- WITHOUT: every caller repeats the switch, and the copies drift. ----

func checkoutWithout(method string, p int64) (string, error) {
	switch method {
	case "card":
		return card{feeBps: 200}.Charge(p), nil
	case "upi":
		return upi{}.Charge(p), nil
	case "wallet":
		return wallet{provider: "demo-pay"}.Charge(p), nil
	}
	return "", ErrUnknownMethod
}

// refundWithout was written before wallets existed and was never updated.
func refundWithout(method string, p int64) (string, error) {
	switch method {
	case "card":
		return card{feeBps: 200}.Refund(p), nil
	case "upi":
		return upi{}.Refund(p), nil
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownMethod, method)
}

// ---- WITH: callers depend on the factory and the interface only. ----

func checkout(method string, p int64) (string, error) {
	g, err := NewGateway(method)
	if err != nil {
		return "", err
	}
	return g.Charge(p), nil
}

func refund(method string, p int64) (string, error) {
	g, err := NewGateway(method)
	if err != nil {
		return "", err
	}
	return g.Refund(p), nil
}

func show(s string, err error) {
	if err != nil {
		s = "ERROR: " + err.Error()
	}
	fmt.Println("  " + s)
}

func main() {
	fmt.Println("WITHOUT a factory (switch copied into checkout and refund):")
	show(checkoutWithout("wallet", 49900))
	show(refundWithout("wallet", 49900))
	fmt.Println("  -> money was taken but cannot be returned: the two switches drifted")

	fmt.Println("WITH a simple factory:")
	for _, m := range []string{"card", "upi", "wallet", "cheque"} {
		show(checkout(m, 49900))
		show(refund(m, 49900))
	}
}
