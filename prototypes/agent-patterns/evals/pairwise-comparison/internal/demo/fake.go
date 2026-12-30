package demo

import (
	"fmt"
	"regexp"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

var slots = regexp.MustCompile(`(?s)<answer_a>(.*)</answer_a>\n<answer_b>(.*)</answer_b>`)

// biasedJudge is NOT a model. It is a rule with two biases planted on purpose,
// so that the harness has something to detect:
//  1. position: if it sees a gap of at most one quality point, it picks slot A;
//  2. verbosity: an answer at least twice as long looks two points better.
//
// The quality numbers come from the fixture, standing in for the judge's taste.
func biasedJudge(quality map[string]int) *kit.Fake {
	perceived := func(text, other string) int {
		q := quality[strings.TrimSuffix(text, padding)]
		if len(text) >= 2*len(other) {
			q += 2
		}
		return q
	}
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		m := slots.FindStringSubmatch(req.Messages[0].Text)
		if m == nil {
			return nil, fmt.Errorf("scripted judge: unrecognised prompt")
		}
		diff := perceived(m[1], m[2]) - perceived(m[2], m[1])
		winner := "A"
		if diff < -1 {
			winner = "B"
		}
		return kit.Say(`{"winner":"` + winner + `"}`)(req)
	})
}
