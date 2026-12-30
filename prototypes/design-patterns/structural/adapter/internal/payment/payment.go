// Package payment holds the interface OUR application wants (the target) and
// one adapter per vendor SDK (the adaptees).
package payment

import (
	"context"
	"errors"
	"fmt"

	"prototypes/design-patterns/structural/adapter/internal/vendors"
)

// ErrDeclined is our single meaning of "the card said no".
var ErrDeclined = errors.New("payment declined")

// Money is always in minor units, so no float ever touches an amount.
type Money struct {
	Minor    int64
	Currency string
}

// Processor is the target interface. Checkout knows only this.
type Processor interface {
	Charge(ctx context.Context, card string, m Money) (ref string, err error)
}

// ProcessorFunc adapts a plain function to Processor, the same trick as
// http.HandlerFunc.
type ProcessorFunc func(ctx context.Context, card string, m Money) (string, error)

func (f ProcessorFunc) Charge(ctx context.Context, card string, m Money) (string, error) {
	return f(ctx, card, m)
}

// CentPayAdapter translates the status string into our error value.
type CentPayAdapter struct{ SDK *vendors.CentPay }

func (a CentPayAdapter) Charge(ctx context.Context, card string, m Money) (string, error) {
	// The SDK ignores contexts; the adapter can at least refuse to start.
	if err := ctx.Err(); err != nil {
		return "", err
	}
	r := a.SDK.CreateCharge(m.Minor, m.Currency, card)
	switch r.Status {
	case "OK":
		return r.ID, nil
	case "DECLINED":
		return "", ErrDeclined
	}
	return "", fmt.Errorf("centpay: unknown status %q", r.Status)
}

// DecimalBankAdapter converts minor units to a decimal string and maps codes.
type DecimalBankAdapter struct{ SDK *vendors.DecimalBank }

func (a DecimalBankAdapter) Charge(ctx context.Context, card string, m Money) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if m.Minor <= 0 {
		return "", fmt.Errorf("decimalbank: amount must be positive, got %d", m.Minor)
	}
	// Assumes a two-decimal currency. A real adapter looks up the exponent.
	amount := fmt.Sprintf("%d.%02d", m.Minor/100, m.Minor%100)
	ref, code := a.SDK.Transfer(card, amount, m.Currency)
	switch code {
	case 0:
		return ref, nil
	case 51:
		return "", ErrDeclined
	}
	return "", fmt.Errorf("decimalbank: code %d", code)
}
