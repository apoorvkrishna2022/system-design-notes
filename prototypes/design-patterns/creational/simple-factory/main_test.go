package main

import (
	"errors"
	"testing"
)

func TestEveryChargeableMethodIsRefundable(t *testing.T) {
	for _, m := range []string{"card", "upi", "wallet", "WALLET"} {
		if _, err := checkout(m, 100); err != nil {
			t.Fatalf("charge %s: %v", m, err)
		}
		if _, err := refund(m, 100); err != nil {
			t.Fatalf("refund %s: %v", m, err)
		}
	}
}

func TestUnknownMethod(t *testing.T) {
	g, err := NewGateway("cheque")
	if g != nil || !errors.Is(err, ErrUnknownMethod) {
		t.Fatalf("got %v, %v", g, err)
	}
}
