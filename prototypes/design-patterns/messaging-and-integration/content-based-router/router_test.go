package main

import (
	"encoding/json"
	"testing"
)

func TestRouting(t *testing.T) {
	var rules []Rule
	if err := json.Unmarshal([]byte(config), &rules); err != nil {
		t.Fatal(err)
	}
	r := NewRouter(rules)
	want := []string{"card-acquirer", "upi-switch", "manual-review", "sepa-gateway", Unroutable}
	for i, p := range payments {
		if got, _ := r.Route(p); got != want[i] {
			t.Errorf("%s: got %s want %s", p.ID, got, want[i])
		}
	}
	edge := Payment{Method: "card", Amount: 1_000_000}
	if got, _ := r.Route(edge); got != "manual-review" {
		t.Errorf("threshold is inclusive, got %s", got)
	}
}
