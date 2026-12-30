package main

import (
	"errors"
	"testing"
)

func TestAllFormatsBecomeTheSameEvent(t *testing.T) {
	for _, m := range inbox[:3] {
		e, err := Translate(m.provider, []byte(m.raw))
		if err != nil || e.Minor != 1999 || e.Currency != "USD" || !e.Paid {
			t.Errorf("%s: %+v %v", m.provider, e, err)
		}
	}
	if _, err := Translate("delta", nil); !errors.Is(err, ErrUnknownFormat) {
		t.Errorf("got %v", err)
	}
	if _, err := Translate("gamma", []byte("only|two")); err == nil {
		t.Error("malformed line accepted")
	}
}

func TestParseMinor(t *testing.T) {
	for in, want := range map[string]int64{"19.99": 1999, "5": 500, "0.5": 50, "1.15": 115} {
		if got, err := parseMinor(in); err != nil || got != want {
			t.Errorf("%s: %d %v", in, got, err)
		}
	}
	for _, bad := range []string{"", ".5", "1.999", "-1", "abc"} {
		if _, err := parseMinor(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
