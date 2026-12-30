// Package service implements Chain-of-Verification (CoVe): draft a list, plan
// one check question per item, answer each question in a FRESH context that
// cannot see the draft, then revise.
package service

import (
	"context"
	"fmt"
	"strings"
	"sync"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/internal/shared"
)

const maxItems = 8 // bounds both the fan-out and the cost

type Check struct {
	Item     string
	Question string
	Kept     bool
	Evidence string
}

type Result struct {
	Baseline []string
	Checks   []Check
	Kept     []string
	Answer   string
}

type Verifier struct{ Model kit.Model }

const system = "Be factual. Reply in exactly the format asked."

// Run answers the question. criterion is what every listed item must satisfy.
func (v Verifier) Run(ctx context.Context, question, criterion string) (Result, error) {
	var res Result
	reply, err := kit.Ask(ctx, v.Model, "baseline", system, question+`
Reply only with JSON: {"items": ["..."]}`)
	if err != nil {
		return res, err
	}
	var base struct {
		Items []string `json:"items"`
	}
	if err := shared.ParseJSON(reply, &base); err != nil {
		return res, fmt.Errorf("baseline: %w", err)
	}
	seen := map[string]bool{}
	for _, it := range base.Items {
		if !seen[it] && len(res.Baseline) < maxItems {
			seen[it] = true
			res.Baseline = append(res.Baseline, it)
		}
	}

	reply, err = kit.Ask(ctx, v.Model, "planner", system, fmt.Sprintf(
		"Each item must satisfy: %s\nItems: %s\n"+`Write one check question per item. Reply only with JSON: {"questions": [{"item": "...", "question": "..."}]}`,
		criterion, strings.Join(res.Baseline, ", ")))
	if err != nil {
		return res, err
	}
	var plan struct {
		Questions []struct {
			Item     string `json:"item"`
			Question string `json:"question"`
		} `json:"questions"`
	}
	if err := shared.ParseJSON(reply, &plan); err != nil {
		return res, fmt.Errorf("plan: %w", err)
	}
	questions := map[string]string{}
	for _, q := range plan.Questions {
		if seen[q.Item] { // questions about items we never listed are ignored
			questions[q.Item] = q.Question
		}
	}

	// Factored verification: independent requests, run concurrently.
	res.Checks = make([]Check, len(res.Baseline))
	errs := make([]error, len(res.Baseline))
	var wg sync.WaitGroup
	for i, item := range res.Baseline {
		res.Checks[i] = Check{Item: item, Question: questions[item], Evidence: "no question planned"}
		if questions[item] == "" {
			continue // unverified items are dropped, not assumed true
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := &res.Checks[i]
			reply, err := kit.Ask(ctx, v.Model, fmt.Sprintf("check-%d", i+1), system, fmt.Sprintf(
				"%s\n"+`Reply only with JSON: {"holds": bool, "evidence": "..."} where holds means the subject satisfies: %s`,
				c.Question, criterion))
			if err != nil {
				errs[i] = err
				return
			}
			var a struct {
				Holds    bool   `json:"holds"`
				Evidence string `json:"evidence"`
			}
			if shared.ParseJSON(reply, &a) != nil {
				c.Evidence = "unreadable answer"
				return
			}
			c.Kept, c.Evidence = a.Holds, a.Evidence
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return res, err
		}
	}
	var dropped []string
	for _, c := range res.Checks {
		if c.Kept {
			res.Kept = append(res.Kept, c.Item)
		} else {
			dropped = append(dropped, c.Item)
		}
	}

	answer, err := kit.Ask(ctx, v.Model, "reviser", system, fmt.Sprintf(
		"%s\nAnswer in one sentence using only these verified items: %s", question, strings.Join(res.Kept, ", ")))
	if err != nil {
		return res, err
	}
	res.Answer = answer
	for _, d := range dropped { // the reviser may sneak a rejected item back in
		if strings.Contains(strings.ToLower(answer), strings.ToLower(d)) {
			res.Answer = "Verified: " + strings.Join(res.Kept, ", ")
		}
	}
	return res, nil
}
