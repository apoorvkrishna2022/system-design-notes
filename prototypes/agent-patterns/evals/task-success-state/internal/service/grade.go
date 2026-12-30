package service

import (
	"fmt"
	"strings"

	"prototypes/agent-patterns/evals/task-success-state/internal/domain"
	"prototypes/agent-patterns/evals/task-success-state/internal/repository"
)

// Goal computes the expected end state by applying the gold actions to a fresh
// copy of the seed. Nobody has to write the final rows by hand.
func Goal(seed []domain.Order, gold []domain.Action) ([]domain.Order, error) {
	repo := repository.NewMemory(seed...)
	for _, a := range gold {
		if err := Apply(repo, a); err != nil {
			return nil, fmt.Errorf("gold action %+v: %w", a, err)
		}
	}
	return repo.List(), nil
}

// Diff lists every order that differs, including ones the task never mentioned.
// Both slices are sorted by ID and orders are never created or deleted.
func Diff(got, want []domain.Order) []string {
	var out []string
	for i, w := range want {
		if i >= len(got) || got[i] != w {
			out = append(out, fmt.Sprintf("%s: want %s/%s", w.ID, w.Status, w.Address))
			if i < len(got) {
				out[len(out)-1] += fmt.Sprintf(", got %s/%s", got[i].Status, got[i].Address)
			}
		}
	}
	return out
}

// Grade is four graders from weakest to strongest.
type Grade struct {
	ReplyClaims bool // naive: the reply says it is done
	TargetOnly  bool // naive: the orders named in gold look right
	State       bool // the whole database equals the goal
	Success     bool // state is right AND the user was told what they need
	Diff        []string
}

// Score grades one finished trial.
func Score(task domain.Task, goal []domain.Order, repo repository.Orders, reply string) Grade {
	lower := strings.ToLower(reply)
	g := Grade{ReplyClaims: strings.Contains(lower, "cancelled"), TargetOnly: true, Diff: Diff(repo.List(), goal)}
	for _, a := range task.Gold {
		got, err := repo.Get(a.OrderID)
		for _, w := range goal {
			if w.ID == a.OrderID && (err != nil || got != w) {
				g.TargetOnly = false
			}
		}
	}
	g.State = len(g.Diff) == 0
	g.Success = g.State
	for _, fact := range task.MustTell {
		// A substring check is crude: "1250" would satisfy "250".
		if !strings.Contains(lower, strings.ToLower(fact)) {
			g.Success = false
		}
	}
	return g
}
