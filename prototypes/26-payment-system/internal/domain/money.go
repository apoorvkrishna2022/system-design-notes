// Package domain holds the entities of the payment system. It imports no other layer.
package domain

// Money is always an integer count of minor units (cents). Floating point cannot
// represent 0.10 exactly, so sums drift; the API carries amounts as strings and
// we convert them without ever going through a float.

import (
	"fmt"
	"strconv"
	"strings"
)

// Cents is an amount in minor units.
type Cents int64

const maxCents = 1_000_000_000_00 // sanity limit that also rules out overflow

// ParseAmount turns "3.15" into 315.
func ParseAmount(s string) (Cents, error) {
	whole, frac, hasDot := strings.Cut(s, ".")
	if whole == "" || (hasDot && frac == "") || len(frac) > 2 {
		return 0, fmt.Errorf("bad amount %q", s)
	}
	frac += strings.Repeat("0", 2-len(frac))
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("bad amount %q", s)
		}
	}
	n, err := strconv.ParseInt(whole+frac, 10, 64)
	if err != nil || n <= 0 || n > maxCents {
		return 0, fmt.Errorf("amount %q out of range", s)
	}
	return Cents(n), nil
}

func (c Cents) String() string {
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	return fmt.Sprintf("%s$%d.%02d", sign, c/100, c%100)
}

// Fee computes a fee in basis points (290 = 2.9%), rounding half up. The caller
// gives the merchant "amount - fee", so the rounding remainder has exactly one
// owner and no cent is created or lost.
func Fee(amount Cents, bps int64) Cents {
	return Cents((int64(amount)*bps + 5000) / 10000)
}
