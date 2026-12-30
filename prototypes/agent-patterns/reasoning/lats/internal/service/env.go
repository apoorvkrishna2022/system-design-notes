package service

import (
	"fmt"
	"strings"

	"prototypes/agent-patterns/reasoning/lats/internal/domain"
	"prototypes/agent-patterns/reasoning/lats/internal/repository"
)

// Env executes actions. It has no hidden state: a state is its action history,
// so the search can jump back to any node, which a real website would not
// always allow.
type Env struct {
	Catalogue repository.Catalogue
	Task      domain.Task
}

// Act runs "search <word>" or "buy <id>". Actions are untrusted model text.
func (e Env) Act(action string) (observation string, terminal bool, reward float64, err error) {
	verb, arg, _ := strings.Cut(strings.TrimSpace(action), " ")
	switch {
	case verb == "search" && arg != "" && len(arg) <= 30:
		var lines []string
		for _, i := range e.Catalogue.Search(arg) {
			lines = append(lines, fmt.Sprintf("%s %s, %s, %d", i.ID, i.Name, i.Colour, i.Price))
		}
		if len(lines) == 0 {
			return "no results", false, 0, nil
		}
		return strings.Join(lines, "; "), false, 0, nil
	case verb == "buy":
		item, err := e.Catalogue.Get(arg)
		if err != nil {
			return "", false, 0, err
		}
		r := e.Task.Reward(item)
		return fmt.Sprintf("bought %s: reward %.2f", item.ID, r), true, r, nil
	}
	return "", false, 0, fmt.Errorf("invalid action %q", action)
}
