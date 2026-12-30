package service

import (
	"context"
	"slices"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestFactoredAndFailClosed(t *testing.T) {
	fake := kit.NewFake().
		On("baseline", kit.Say(`{"items":["aa","bb","cc","dd","aa"]}`)).
		On("planner", kit.Say(`{"questions":[{"item":"aa","question":"q1"},{"item":"bb","question":"q2"},{"item":"cc","question":"q3"},{"item":"zz","question":"q4"}]}`)).
		On("check-1", kit.Say(`{"holds":true,"evidence":""}`)).
		On("check-2", kit.Say(`{"holds":false,"evidence":""}`)).
		On("check-3", kit.Say("probably")).
		On("reviser", kit.Say("aa"))
	res, err := Verifier{Model: fake}.Run(context.Background(), "SECRETQ", "c")
	if err != nil || !slices.Equal(res.Kept, []string{"aa"}) || len(res.Baseline) != 4 || res.Answer != "aa" {
		t.Fatal(res, err)
	}
	for _, r := range fake.Calls() {
		if strings.HasPrefix(r.Agent, "check-") {
			p := r.Messages[0].Text
			if len(r.Messages) != 1 || strings.Contains(p, "SECRETQ") || strings.Contains(p, "bb, cc") {
				t.Fatal("check saw the draft:", p)
			}
		}
	}
}
