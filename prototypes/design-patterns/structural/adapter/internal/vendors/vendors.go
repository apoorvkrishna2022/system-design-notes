// Package vendors stands in for two third-party payment SDKs. Pretend you
// cannot edit this code: the two APIs disagree about units, types and how
// failure is reported. All names are fictional.
package vendors

import (
	"fmt"
	"strconv"
	"sync"
)

// CentPay takes integer minor units and reports failure in a status field.
type CentPay struct {
	mu  sync.Mutex
	seq int
}

type CentResult struct {
	ID     string
	Status string // "OK" or "DECLINED"
}

func (c *CentPay) CreateCharge(amountMinor int64, currency, card string) CentResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seq++
	if card == "card-declined" {
		return CentResult{Status: "DECLINED"}
	}
	return CentResult{ID: fmt.Sprintf("cp_%d_%s%d", c.seq, currency, amountMinor), Status: "OK"}
}

// DecimalBank takes a decimal string in major units ("12.50") and returns a
// numeric code. It also records what it was asked to move.
type DecimalBank struct {
	mu    sync.Mutex
	moved []string
}

// Transfer returns code 0 for success and 51 for insufficient funds.
func (d *DecimalBank) Transfer(card, amount, iso string) (ref string, code int) {
	if _, err := strconv.ParseFloat(amount, 64); err != nil {
		return "", 30
	}
	if card == "card-declined" {
		return "", 51
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.moved = append(d.moved, iso+" "+amount)
	return "db_" + strconv.Itoa(len(d.moved)), 0
}

// Last returns the most recent amount the bank moved.
func (d *DecimalBank) Last() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.moved) == 0 {
		return ""
	}
	return d.moved[len(d.moved)-1]
}
