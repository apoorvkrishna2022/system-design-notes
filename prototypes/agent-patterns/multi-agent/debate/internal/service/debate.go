// Package service runs the debate: independent answers, then rounds in which
// each debater reads the others, then a vote.
package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/debate/internal/domain"
	"prototypes/agent-patterns/multi-agent/debate/internal/repository"
	"prototypes/agent-patterns/multi-agent/internal/agent"
)

// ErrUndecided means there is no majority and nothing passed verification.
var ErrUndecided = errors.New("debate undecided")

// Debate holds the settings.
type Debate struct {
	Model    kit.Model
	Debaters []string
	Rounds   int // default 2
	Store    repository.Rounds
	// Verify, when set, checks a candidate in code. It outranks the vote.
	Verify func(int) bool
}

// Run debates a question whose answer is an integer.
func (d Debate) Run(ctx context.Context, question string) (domain.Verdict, error) {
	rounds := d.Rounds
	if rounds <= 0 {
		rounds = 2
	}
	last := 0
	for r := 1; r <= rounds; r++ {
		if err := d.round(ctx, r, question); err != nil {
			return domain.Verdict{}, err
		}
		last = r
		if _, votes := majority(d.Store.Round(r)); votes == len(d.Debaters) {
			break // unanimous: more rounds only cost money
		}
	}
	return d.judge(last)
}

// round asks all debaters at once. Each sees the previous round only, never the
// answers being written now.
func (d Debate) round(ctx context.Context, r int, question string) error {
	previous := d.Store.Round(r - 1)
	out := make([]domain.Position, len(d.Debaters))
	errs := make([]error, len(d.Debaters))
	var wg sync.WaitGroup
	for i, name := range d.Debaters {
		var b strings.Builder
		b.WriteString(question)
		for _, p := range previous {
			if p.Debater != name {
				fmt.Fprintf(&b, "\nAnother agent (%s) argued: %s", p.Debater, p.Reason)
			}
		}
		if r > 1 {
			b.WriteString("\nCheck their reasoning and give your updated answer.")
		}
		wg.Go(func() {
			text, err := agent.Run(ctx, d.Model, agent.Agent{Name: name, System: "Reason briefly, then end with a line: ANSWER: <integer>"}, b.String())
			out[i], errs[i] = domain.Position{Round: r, Debater: name, Reason: text}, err
			out[i].Answer, out[i].Answered = parseAnswer(text)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}
	d.Store.Add(out...)
	return nil
}

func parseAnswer(text string) (int, bool) {
	i := strings.LastIndex(text, "ANSWER:")
	if i < 0 {
		return 0, false
	}
	f := strings.Fields(text[i+len("ANSWER:"):])
	if len(f) == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSuffix(f[0], "."))
	return n, err == nil
}

// majority returns the most common answer; a tie reports zero votes.
func majority(ps []domain.Position) (answer, votes int) {
	count := map[int]int{}
	tie := false
	for _, p := range ps {
		if !p.Answered {
			continue
		}
		count[p.Answer]++
		switch n := count[p.Answer]; {
		case n > votes:
			answer, votes, tie = p.Answer, n, false
		case n == votes && p.Answer != answer:
			tie = true
		}
	}
	if tie {
		return 0, 0
	}
	return answer, votes
}

func (d Debate) judge(last int) (domain.Verdict, error) {
	final := d.Store.Round(last)
	answer, votes := majority(final)
	if d.Verify == nil {
		if votes*2 <= len(d.Debaters) {
			return domain.Verdict{}, ErrUndecided
		}
		return domain.Verdict{Answer: answer, Votes: votes}, nil
	}
	candidates := []int{}
	if votes > 0 {
		candidates = append(candidates, answer)
	}
	for _, p := range d.Store.All() {
		if p.Answered {
			candidates = append(candidates, p.Answer)
		}
	}
	for _, c := range candidates {
		if d.Verify(c) {
			n := 0
			for _, p := range final {
				if p.Answered && p.Answer == c {
					n++
				}
			}
			return domain.Verdict{Answer: c, Votes: n, Verified: true}, nil
		}
	}
	return domain.Verdict{}, fmt.Errorf("%w: no proposed answer passes the check", ErrUndecided)
}
