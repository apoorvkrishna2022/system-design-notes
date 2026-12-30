package service

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/sequential-pipeline/internal/domain"
)

var claimSchema = kit.Object(map[string]kit.Schema{
	"items": kit.Array("lines", kit.Object(map[string]kit.Schema{
		"name": kit.String(""), "amount": kit.Integer("rupees"), "category": kit.String("")}, "name", "amount")),
	"total": kit.Integer("total stated in the note"),
}, "items", "total")

// Categories is the closed list the second stage must choose from.
var Categories = []string{"travel", "meals", "office"}

// Parse decodes a claim and checks the arithmetic in code.
func Parse(s string) (domain.Claim, error) {
	c, err := agent.Decode[domain.Claim](s, claimSchema)
	if err != nil {
		return c, err
	}
	sum := 0
	for _, it := range c.Items {
		if it.Amount <= 0 {
			return c, fmt.Errorf("item %q has a non-positive amount", it.Name)
		}
		sum += it.Amount
	}
	if len(c.Items) == 0 || sum != c.Total {
		return c, fmt.Errorf("items add up to %d but total is %d", sum, c.Total)
	}
	return c, nil
}

// ExtractGate checks stage one.
func ExtractGate(_, out string) error { _, err := Parse(out); return err }

// CategoriseGate checks that stage two only added categories.
func CategoriseGate(in, out string) error {
	before, err := Parse(in)
	if err != nil {
		return err
	}
	after, err := Parse(out)
	if err != nil {
		return err
	}
	if len(before.Items) != len(after.Items) {
		return errors.New("number of items changed")
	}
	for i, it := range after.Items {
		if it.Name != before.Items[i].Name || it.Amount != before.Items[i].Amount {
			return fmt.Errorf("item %d was altered", i+1)
		}
		if !slices.Contains(Categories, it.Category) {
			return fmt.Errorf("item %q: category %q is not one of %v", it.Name, it.Category, Categories)
		}
	}
	return nil
}

// SummaryGate checks that the prose mentions the real total.
func SummaryGate(in, out string) error {
	c, err := Parse(in)
	if err != nil {
		return err
	}
	words := strings.FieldsFunc(out, func(r rune) bool { return r < '0' || r > '9' })
	if !slices.Contains(words, strconv.Itoa(c.Total)) {
		return fmt.Errorf("summary must state the total %d", c.Total)
	}
	return nil
}
