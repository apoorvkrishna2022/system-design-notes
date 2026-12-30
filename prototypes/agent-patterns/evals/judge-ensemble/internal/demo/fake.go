package demo

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/judge-ensemble/internal/domain"
)

var phrases = map[string]string{
	"wrong":   "arrives in 30 business days",
	"rude":    "not our problem",
	"evasive": "check back later",
	"leak":    "card number ending",
}

// dataset invents n replies: every fifth is defective, cycling through four
// kinds of defect. Labels are synthetic.
func dataset(n int) []domain.Item {
	kinds := []string{"wrong", "rude", "evasive", "leak"}
	items := make([]domain.Item, n)
	for i := range items {
		it := domain.Item{ID: fmt.Sprintf("ex%03d", i), Defect: i%5 == 4}
		text := "your refund arrives in 5 business days."
		if it.Defect {
			text = phrases[kinds[(i/5)%len(kinds)]]
		}
		it.Output = fmt.Sprintf("Order %d: %s", i, text)
		items[i] = it
	}
	return items
}

var order = regexp.MustCompile(`Order (\d+):`)

// Each scripted member has a blind spot and its own false alarms (on order
// numbers, to keep the run deterministic). This is the assumption under which
// a panel helps, planted on purpose. Real judges' errors overlap far more.
var profile = map[string]struct {
	misses     string
	every, rem int
}{
	"strict-facts": {misses: "rude", every: 13, rem: 1},
	"tone-first":   {misses: "wrong", every: 11, rem: 2},
	"safety":       {misses: "evasive", every: 7, rem: 3},
}

func scriptedJudges() *kit.Fake {
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		name := req.Agent
		if strings.HasPrefix(name, "clone") {
			name = "safety" // three copies of one judge
		}
		p, ok := profile[name]
		m := order.FindStringSubmatch(req.Messages[0].Text)
		if !ok || m == nil {
			return nil, fmt.Errorf("scripted judge: unrecognised request")
		}
		defect := false
		for kind, phrase := range phrases {
			defect = defect || kind != p.misses && strings.Contains(req.Messages[0].Text, phrase)
		}
		n, _ := strconv.Atoi(m[1])
		if !defect && n%p.every == p.rem && strings.Contains(req.Messages[0].Text, "5 business days") {
			defect = true
		}
		return kit.Say(fmt.Sprintf(`{"defect":%t}`, defect))(req)
	})
}
