package domain

import (
	"errors"
	"testing"
)

func TestParseAmount(t *testing.T) {
	for in, want := range map[string]Cents{"3.15": 315, "10": 1000, "0.5": 50} {
		if got, err := ParseAmount(in); err != nil || got != want {
			t.Errorf("%q = %d, %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "-1", "1.234", "1.", "a", "0", "1e3", "99999999999999999"} {
		if _, err := ParseAmount(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestTxnValidateAndReversal(t *testing.T) {
	bad := Txn{ID: "a", Entries: []Entry{{"x", 5}, {"y", -4}}}
	if !errors.Is(bad.Validate(), ErrUnbalanced) {
		t.Fatal("unbalanced accepted")
	}
	ok := Txn{ID: "a", Entries: []Entry{{"x", 5}, {"y", -5}}}
	if r := ok.Reversal(); r.Validate() != nil || r.Entries[0].Amount != -5 {
		t.Fatal(r)
	}
}
