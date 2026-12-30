// Package service holds the code-based graders.
package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"prototypes/agent-patterns/evals/code-based-checks/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

var invoiceSchema = kit.Object(map[string]kit.Schema{
	"lines": kit.Array("invoice lines", kit.Object(map[string]kit.Schema{
		"sku": kit.String("sku"), "qty": kit.Integer("quantity"), "unit_cents": kit.Integer("price"),
	}, "sku", "qty", "unit_cents")),
	"total_cents": kit.Integer("total"),
}, "lines", "total_cents")

// Check verifies one property of a parsed invoice.
type Check struct {
	Name string
	Run  func(domain.Order, domain.Invoice) error
}

// Checks are independent, so a report names everything that is wrong at once.
func Checks() []Check {
	return []Check{
		{"complete", complete},
		{"no-invented", noInvented},
		{"prices", prices},
		{"arithmetic", arithmetic},
	}
}

func complete(o domain.Order, inv domain.Invoice) error {
	got := map[string]int{}
	for _, l := range inv.Lines {
		got[l.SKU] += l.Qty // split lines are fine if they add up
	}
	for _, sku := range slices.Sorted(maps.Keys(o.Qty)) {
		if got[sku] != o.Qty[sku] {
			return fmt.Errorf("%s: ordered %d, invoiced %d", sku, o.Qty[sku], got[sku])
		}
	}
	return nil
}

func noInvented(o domain.Order, inv domain.Invoice) error {
	for _, l := range inv.Lines {
		if _, ok := o.Qty[l.SKU]; !ok {
			return fmt.Errorf("%q was not ordered", l.SKU)
		}
		if l.Qty <= 0 {
			return fmt.Errorf("%q has quantity %d", l.SKU, l.Qty)
		}
	}
	return nil
}

func prices(o domain.Order, inv domain.Invoice) error {
	for _, l := range inv.Lines {
		if want, ok := o.Prices[l.SKU]; ok && l.UnitCents != want {
			return fmt.Errorf("%s priced %d, catalogue says %d", l.SKU, l.UnitCents, want)
		}
	}
	return nil
}

// arithmetic recomputes the total from the catalogue, NOT from the model's own
// lines: lines and total can agree with each other and both be wrong.
func arithmetic(o domain.Order, inv domain.Invoice) error {
	want := 0
	for sku, q := range o.Qty {
		want += q * o.Prices[sku]
	}
	if inv.TotalCents != want {
		return fmt.Errorf("total %d, expected %d", inv.TotalCents, want)
	}
	return nil
}

// Parse is the format gate. Nothing else can run if it fails.
func Parse(reply string) (domain.Invoice, error) {
	var inv domain.Invoice
	raw := []byte(strings.TrimSpace(reply))
	if len(raw) > 8<<10 {
		return inv, errors.New("reply too large")
	}
	if err := invoiceSchema.Validate(raw); err != nil {
		return inv, err
	}
	err := json.Unmarshal(raw, &inv)
	return inv, err
}

// Grade runs the format gate and then every check.
func Grade(o domain.Order, reply string) domain.Report {
	inv, err := Parse(reply)
	report := domain.Report{{Check: "schema", Err: err}}
	if err != nil {
		return report
	}
	for _, c := range Checks() {
		report = append(report, domain.Finding{Check: c.Name, Err: c.Run(o, inv)})
	}
	return report
}
