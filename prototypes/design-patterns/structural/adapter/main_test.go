package main

import (
	"context"
	"errors"
	"testing"

	"prototypes/design-patterns/structural/adapter/internal/payment"
	"prototypes/design-patterns/structural/adapter/internal/vendors"
)

// Every adapter must give the same answers: that is the whole promise.
func TestAdaptersShareOneContract(t *testing.T) {
	m := payment.Money{Minor: 1250, Currency: "INR"}
	for name, p := range map[string]payment.Processor{
		"centpay": payment.CentPayAdapter{SDK: &vendors.CentPay{}},
		"bank":    payment.DecimalBankAdapter{SDK: &vendors.DecimalBank{}},
	} {
		t.Run(name, func(t *testing.T) {
			if ref, err := p.Charge(context.Background(), "card-ok", m); err != nil || ref == "" {
				t.Fatalf("ok card: ref=%q err=%v", ref, err)
			}
			if _, err := p.Charge(context.Background(), "card-declined", m); !errors.Is(err, payment.ErrDeclined) {
				t.Fatalf("declined card: %v", err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, err := p.Charge(ctx, "card-ok", m); !errors.Is(err, context.Canceled) {
				t.Fatalf("cancelled: %v", err)
			}
		})
	}
}

func TestUnitConversion(t *testing.T) {
	bank := &vendors.DecimalBank{}
	a := payment.DecimalBankAdapter{SDK: bank}
	for minor, want := range map[int64]string{5: "INR 0.05", 1250: "INR 12.50", 100000: "INR 1000.00"} {
		if _, err := a.Charge(context.Background(), "card-ok", payment.Money{Minor: minor, Currency: "INR"}); err != nil {
			t.Fatal(err)
		}
		if got := bank.Last(); got != want {
			t.Errorf("minor %d: got %q want %q", minor, got, want)
		}
	}
	if _, err := a.Charge(context.Background(), "card-ok", payment.Money{Minor: -5, Currency: "INR"}); err == nil {
		t.Error("negative amount must be rejected")
	}
}
