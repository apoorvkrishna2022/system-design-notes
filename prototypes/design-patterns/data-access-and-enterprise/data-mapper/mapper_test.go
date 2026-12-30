package main

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestRoundTrip(t *testing.T) {
	m := Mapper{NewDB()}
	o := &Order{ID: "x", PaidAt: time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)}
	for i := range 12 { // more than 10 lines: order must survive
		o.Lines = append(o.Lines, Line{SKU: string(rune('a' + i)), Qty: 1, PriceCents: i})
	}
	m.Save(o)
	got, err := m.Find("x")
	if err != nil || !reflect.DeepEqual(got, o) {
		t.Fatalf("%+v %v", got, err)
	}
	o.Lines = o.Lines[:1]
	m.Save(o)
	if got, _ = m.Find("x"); len(got.Lines) != 1 {
		t.Fatal("removed lines remained in the table")
	}
	if _, err := m.Find("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}
