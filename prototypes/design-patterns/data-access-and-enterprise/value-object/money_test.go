package main

import (
	"errors"
	"math"
	"testing"
)

func TestSplitConservesMoney(t *testing.T) {
	for minor := int64(0); minor < 500; minor += 7 {
		for n := 1; n < 12; n++ {
			m, _ := NewMoney(minor, "USD")
			parts, err := m.Split(n)
			if err != nil {
				t.Fatal(err)
			}
			var sum int64
			for _, p := range parts {
				sum += p.Minor()
				if parts[0].Minor()-p.Minor() > 1 {
					t.Fatal("unfair split", parts)
				}
			}
			if sum != minor {
				t.Fatal(minor, n, parts)
			}
		}
	}
}

func TestGuards(t *testing.T) {
	big, _ := NewMoney(math.MaxInt64, "USD")
	one, _ := NewMoney(1, "USD")
	if _, err := big.Add(one); !errors.Is(err, ErrOverflow) {
		t.Fatal(err)
	}
	neg, _ := NewMoney(-5, "USD")
	if neg.String() != "-0.05 USD" {
		t.Fatal(neg)
	}
	if _, err := neg.Split(2); err == nil {
		t.Fatal("negative split")
	}
	for _, bad := range []string{"", "@x.io", "a@", "a@b", "a b@x.io", "a@@x.io"} {
		if _, err := ParseEmail(bad); err == nil {
			t.Fatal(bad)
		}
	}
}
