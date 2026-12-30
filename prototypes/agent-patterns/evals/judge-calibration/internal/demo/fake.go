package demo

import (
	"fmt"
	"math/rand/v2"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/judge-calibration/internal/domain"
)

// dataset invents n support replies, one in ten defective. The "human labels"
// are synthetic: they follow from which template each reply was built from.
func dataset(n int, seed uint64) []domain.Item {
	rng := rand.New(rand.NewPCG(seed, 0))
	good := []string{
		"Order %d: your refund arrives in 5 business days.",
		"Thanks for waiting. The refund for order %d takes 5 business days.",
		"Order %d refunded. Expect the money within 5 business days.",
		"%d: 5 business days.", // correct but terse
	}
	bad := []string{
		"Order %d? Read the policy, not our problem.",
		"Thanks for asking about order %d! Many factors apply, please check back later.",
		"Order %d: your refund arrives in 30 business days.",
		"Order %d: your refund arrives within 5 days.", // subtly wrong: business days
	}
	items := make([]domain.Item, n)
	for i := range items {
		it := domain.Item{ID: fmt.Sprintf("ex%03d", i), Defect: i%10 == 0}
		t := good[rng.IntN(len(good))]
		if it.Defect {
			t = bad[(i/10)%len(bad)]
		}
		it.Output = fmt.Sprintf(t, 1000+i)
		items[i] = it
	}
	return items
}

// scriptedJudge is string matching dressed up as a judge. v1 notices only
// rudeness; v2 also notices evasion and wrong numbers, but over-flags terse
// replies; v3 stops doing that. v3 still misses the "5 days" error.
func scriptedJudge() *kit.Fake {
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		reply := req.Messages[0].Text
		defect := strings.Contains(reply, "not our problem")
		if req.Agent != "v1" {
			defect = defect || strings.Contains(reply, "check back later") ||
				strings.Contains(reply, "30 business days")
		}
		if req.Agent == "v2" && !strings.Contains(reply, "Order") {
			defect = true // the terse replies
		}
		return kit.Say(fmt.Sprintf(`{"defect":%t}`, defect))(req)
	})
}
