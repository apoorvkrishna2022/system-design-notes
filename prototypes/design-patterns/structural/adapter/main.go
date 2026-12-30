// Demo of the Adapter pattern: one checkout, two incompatible payment SDKs.
package main

import (
	"context"
	"errors"
	"fmt"

	"prototypes/design-patterns/structural/adapter/internal/payment"
	"prototypes/design-patterns/structural/adapter/internal/vendors"
)

// checkoutWithout is the pain: business code knows every SDK's quirks. The
// bank branch was copied from the CentPay branch and passes minor units.
func checkoutWithout(provider string, cp *vendors.CentPay, db *vendors.DecimalBank, card string, minor int64) string {
	switch provider {
	case "centpay":
		r := cp.CreateCharge(minor, "INR", card)
		return r.Status
	case "bank":
		_, code := db.Transfer(card, fmt.Sprint(minor), "INR") // BUG: wants "12.50"
		return fmt.Sprintf("code %d", code)
	}
	return "unknown provider"
}

// checkout is the version with adapters: no vendor names, no unit maths.
func checkout(ctx context.Context, p payment.Processor, card string, m payment.Money) string {
	ref, err := p.Charge(ctx, card, m)
	switch {
	case errors.Is(err, payment.ErrDeclined):
		return "declined, ask for another card"
	case err != nil:
		return "error: " + err.Error()
	}
	return "paid, ref " + ref
}

func main() {
	ctx := context.Background()
	cp, db := &vendors.CentPay{}, &vendors.DecimalBank{}
	price := payment.Money{Minor: 1250, Currency: "INR"}

	fmt.Println("WITHOUT adapter: customer should pay INR 12.50")
	fmt.Println("  bank replied:", checkoutWithout("bank", cp, db, "card-ok", price.Minor))
	fmt.Println("  bank actually moved:", db.Last(), "(100x too much, and it reported success)")

	fmt.Println("\nWITH adapters: same checkout function for every provider")
	processors := []struct {
		name string
		p    payment.Processor
	}{
		{"centpay", payment.CentPayAdapter{SDK: cp}},
		{"decimalbank", payment.DecimalBankAdapter{SDK: db}},
		{"func-adapter", payment.ProcessorFunc(func(_ context.Context, card string, _ payment.Money) (string, error) {
			if card == "card-declined" {
				return "", payment.ErrDeclined
			}
			return "cash_on_delivery", nil
		})},
	}
	for _, x := range processors {
		for _, card := range []string{"card-ok", "card-declined"} {
			fmt.Printf("  %-12s %-13s -> %s\n", x.name, card, checkout(ctx, x.p, card, price))
		}
	}
	fmt.Println("  bank actually moved:", db.Last())
}
