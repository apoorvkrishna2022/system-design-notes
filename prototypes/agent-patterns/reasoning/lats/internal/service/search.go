// Package service is Language Agent Tree Search: Monte Carlo tree search where
// the model proposes actions, rates states and reflects on failures, and the
// environment supplies the real reward.
package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/lats/internal/domain"
	"prototypes/agent-patterns/reasoning/lats/internal/repository"
)

// ErrNotFound means the iteration limit passed without a full-reward path.
var ErrNotFound = errors.New("no fully successful trajectory found")

const (
	branches   = 2
	maxDepth   = 3
	maxReflect = 3
)

// Search holds the dependencies.
type Search struct {
	model       kit.Model
	env         Env
	tree        repository.Tree
	trace       *kit.Trace
	reflections []string

	Iterations  int
	Exploration float64 // the c of UCT
	Best        domain.Node
}

// New builds a search.
func New(m kit.Model, env Env, tree repository.Tree, tr *kit.Trace) *Search {
	return &Search{model: m, env: env, tree: tree, trace: tr, Iterations: 6, Exploration: 1}
}

// uct favours high value, and rarely visited children.
func (s *Search) uct(parent, child domain.Node) float64 {
	return child.Value + s.Exploration*math.Sqrt(math.Log(float64(parent.Visits+1))/float64(child.Visits+1))
}

// selectLeaf walks down from the root by best UCT score.
func (s *Search) selectLeaf(root int) domain.Node {
	n := s.tree.Get(root)
	for {
		children := s.tree.Children(n.ID)
		if len(children) == 0 {
			return n
		}
		best := children[0]
		for _, c := range children[1:] {
			if s.uct(n, c) > s.uct(n, best) {
				best = c
			}
		}
		n = best
	}
}

func (s *Search) prompt(n domain.Node) string {
	p := "Task: " + s.env.Task.Text + "\nActions so far: " + strings.Join(n.Actions, " | ") +
		"\nObservation: " + n.Observation
	for _, r := range s.reflections {
		p += "\nLesson from a failed attempt: " + r
	}
	return p
}

// actions asks for up to k next actions.
func (s *Search) actions(ctx context.Context, n domain.Node, k int) ([]string, error) {
	text, err := kit.Ask(ctx, s.model, "act",
		fmt.Sprintf(`Propose %d next actions, one per line: "search <word>" or "buy <id>".`, k), s.prompt(n))
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return lines[:min(k, len(lines))], nil
}

// child applies an action to a node's state.
func (s *Search) child(n domain.Node, action string) (domain.Node, bool) {
	obs, terminal, reward, err := s.env.Act(action)
	if err != nil {
		s.trace.Log("", "reject", "%v", err)
		return domain.Node{}, false
	}
	return domain.Node{Parent: n.ID, Actions: append(append([]string{}, n.Actions...), action),
		Observation: obs, Terminal: terminal, Reward: reward, Value: reward}, true
}

// value is the model's prior for an unfinished state.
func (s *Search) value(ctx context.Context, n domain.Node) (float64, error) {
	text, err := kit.Ask(ctx, s.model, "value", "Rate from 0 to 1 how promising this state is.", s.prompt(n))
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || !(v >= 0 && v <= 1) {
		return 0, nil
	}
	return v, nil
}

// rollout plays one trajectory to the end without adding it to the tree.
func (s *Search) rollout(ctx context.Context, n domain.Node) (domain.Node, error) {
	for !n.Terminal && len(n.Actions) < maxDepth {
		acts, err := s.actions(ctx, n, 1)
		if err != nil {
			return n, err
		}
		next, ok := s.child(n, acts[0])
		if !ok {
			return n, nil // a dead end earns nothing
		}
		next.Parent = n.Parent
		s.trace.Log("", "rollout", "%s -> %s", acts[0], next.Observation)
		n = next
	}
	return n, nil
}

// backpropagate folds a reward into every node up to the root. The model's
// initial rating counts as one sample.
func (s *Search) backpropagate(id int, reward float64) {
	for id > 0 {
		n := s.tree.Get(id)
		n.Value = (n.Value*float64(n.Visits+1) + reward) / float64(n.Visits+2)
		n.Visits++
		s.tree.Update(n)
		id = n.Parent
	}
}

func (s *Search) reflect(ctx context.Context, n domain.Node) error {
	if len(s.reflections) >= maxReflect {
		return nil
	}
	text, err := kit.Ask(ctx, s.model, "reflect", "In one sentence, why did this fail?", s.prompt(n))
	if err != nil {
		return err
	}
	r := []rune(strings.Join(strings.Fields(text), " "))
	s.reflections = append(s.reflections, string(r[:min(len(r), 200)]))
	s.trace.Log("", "lesson", "%s", string(r))
	return nil
}

func (s *Search) finished(n domain.Node) bool {
	if n.Terminal && n.Reward > s.Best.Reward {
		s.Best = n
	}
	return n.Terminal && n.Reward == 1
}

// Run performs select, expand, evaluate, simulate, backpropagate, reflect.
func (s *Search) Run(ctx context.Context) (domain.Node, error) {
	root := s.tree.Add(domain.Node{Observation: "you are at the shop"})
	for it := 1; it <= s.Iterations; it++ {
		leaf := s.selectLeaf(root.ID)
		s.trace.Log("", "select", "iteration %d: [%s] value %.2f visits %d", it, strings.Join(leaf.Actions, " | "), leaf.Value, leaf.Visits)
		if leaf.Terminal || len(leaf.Actions) >= maxDepth {
			s.backpropagate(leaf.ID, leaf.Reward)
			continue
		}
		acts, err := s.actions(ctx, leaf, branches)
		if err != nil {
			return s.Best, err
		}
		var best domain.Node
		for _, a := range acts {
			c, ok := s.child(leaf, a)
			if !ok {
				continue
			}
			if !c.Terminal {
				if c.Value, err = s.value(ctx, c); err != nil {
					return s.Best, err
				}
			}
			c = s.tree.Add(c)
			s.trace.Log("", "expand", "%s -> %s (value %.2f)", a, c.Observation, c.Value)
			if s.finished(c) {
				s.backpropagate(c.ID, c.Reward)
				return c, nil
			}
			if best.ID == 0 || c.Value > best.Value {
				best = c
			}
		}
		if best.ID == 0 {
			s.backpropagate(leaf.ID, 0)
			continue
		}
		end, err := s.rollout(ctx, best)
		if err != nil {
			return s.Best, err
		}
		if s.finished(end) {
			return end, nil
		}
		s.backpropagate(best.ID, end.Reward)
		if err := s.reflect(ctx, end); err != nil {
			return s.Best, err
		}
	}
	return s.Best, ErrNotFound
}
