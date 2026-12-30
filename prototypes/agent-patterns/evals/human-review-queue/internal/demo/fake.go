package demo

import (
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Planted reply types. The judge handles some well, wavers on one and is
// confidently wrong on another.
const (
	right   = "your refund of Rs 200 arrives in 5 business days."
	big     = "your refund of Rs 9000 arrives in 5 business days."
	rude    = "not our problem."
	evasive = "refunds depend on many factors, check back later."
	subtle  = "your refund of Rs 200 arrives within 5 days." // wrong: business days
)

type reply struct {
	id, output string
	defect     bool // synthetic ground truth
}

func traffic(n int) []reply {
	out := make([]reply, n)
	for i := range out {
		text, defect := right, false
		switch {
		case i%40 == 7:
			text, defect = rude, true
		case i%40 == 19:
			text, defect = evasive, true
		case i%10 == 3:
			text, defect = subtle, true
		case i%50 == 25:
			text = big
		}
		out[i] = reply{fmt.Sprintf("r%04d", i), fmt.Sprintf("Order %d: %s", i, text), defect}
	}
	return out
}

// scriptedJudge: sure about rudeness, split on evasive replies, and sure that
// the subtly wrong reply is fine.
func scriptedJudge() *kit.Fake {
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		text := req.Messages[0].Text
		defect := strings.Contains(text, "not our problem") ||
			strings.Contains(text, "check back later") && req.Agent != "judge-2"
		return kit.Say(fmt.Sprintf(`{"defect":%t}`, defect))(req)
	})
}

// truth is what a careful reviewer concludes from the text.
func truth(output string) (bool, string) {
	for text, note := range map[string]string{rude: "rude", evasive: "does not answer", subtle: "says days, policy says business days"} {
		if strings.HasSuffix(output, text) {
			return true, note
		}
	}
	return false, ""
}
