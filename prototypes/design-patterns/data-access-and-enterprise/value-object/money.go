package main

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrCurrency = errors.New("currency mismatch")
	ErrOverflow = errors.New("money overflow")
	ErrSplit    = errors.New("cannot split")
)

// Money has no identity: two values with equal fields are the same thing. It
// is immutable (unexported fields, value receivers) and comparable with ==.
type Money struct {
	minor    int64 // smallest unit: cents, paise
	currency string
}

func NewMoney(minor int64, currency string) (Money, error) {
	if len(currency) != 3 {
		return Money{}, fmt.Errorf("bad currency code %q", currency)
	}
	return Money{minor, currency}, nil
}

func (m Money) Minor() int64 { return m.minor }

// String assumes two decimal places; real currencies have 0, 2 or 3.
func (m Money) String() string {
	sign, v := "", uint64(m.minor)
	if m.minor < 0 {
		sign, v = "-", -v
	}
	return fmt.Sprintf("%s%d.%02d %s", sign, v/100, v%100, m.currency)
}

func (m Money) Add(o Money) (Money, error) {
	if m.currency != o.currency {
		return Money{}, ErrCurrency
	}
	if (o.minor > 0 && m.minor > math.MaxInt64-o.minor) || (o.minor < 0 && m.minor < math.MinInt64-o.minor) {
		return Money{}, ErrOverflow
	}
	return Money{m.minor + o.minor, m.currency}, nil
}

// Split divides into n parts that add up to exactly m; the first parts take
// the leftover cents.
func (m Money) Split(n int) ([]Money, error) {
	if n <= 0 || m.minor < 0 {
		return nil, ErrSplit
	}
	q, r := m.minor/int64(n), m.minor%int64(n)
	parts := make([]Money, n)
	for i := range parts {
		parts[i] = Money{q, m.currency}
		if int64(i) < r {
			parts[i].minor++
		}
	}
	return parts, nil
}
