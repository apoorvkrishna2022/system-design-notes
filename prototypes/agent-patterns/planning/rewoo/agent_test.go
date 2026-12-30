package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestAlwaysTwoCalls(t *testing.T) {
	fake := scenario(scenarios[0].plan)
	a := &Agent{Model: fake, Tools: tools()}
	got, err := a.Run(context.Background(), scenarios[0].task)
	if err != nil || got != "Total in cents: 145" || len(fake.Calls()) != 2 {
		t.Fatal(got, err, len(fake.Calls()))
	}
}

func TestToolErrorReachesSolver(t *testing.T) {
	a := &Agent{Model: scenario(scenarios[1].plan), Tools: tools()}
	got, err := a.Run(context.Background(), scenarios[1].task)
	if err != nil || !strings.Contains(got, "cannot give a total") {
		t.Fatal(got, err)
	}
}

func TestParseRejects(t *testing.T) {
	for _, bad := range []string{"", "please call price", "#E1 = sum[#E1]", "#E1 = price[a]\n#E1 = price[b]", strings.Repeat("#E1 = price[a]\n", 9)} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestEvidenceCannotInjectArguments(t *testing.T) {
	raw := args(Call{Tool: "price", Input: "#E1"}, map[string]string{"#E1": `x","admin":"true`})
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || len(m) != 1 {
		t.Fatal(string(raw), err)
	}
}
