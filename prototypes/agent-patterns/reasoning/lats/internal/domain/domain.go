// Package domain is the shopping task and the search tree node.
package domain

// Item is a product.
type Item struct {
	ID, Name, Kind, Colour string
	Price                  int
}

// Task states what a good purchase must satisfy.
type Task struct {
	Text, Kind, Colour string
	MaxPrice           int
}

// Reward is the environment's feedback: the fraction of requirements met. It
// comes from code, not from the model's opinion of itself.
func (t Task) Reward(i Item) float64 {
	met := 0
	for _, ok := range []bool{i.Kind == t.Kind, i.Colour == t.Colour, i.Price <= t.MaxPrice} {
		if ok {
			met++
		}
	}
	return float64(met) / 3
}

// Node is a state reached by a sequence of actions, with its MCTS statistics.
type Node struct {
	ID, Parent  int
	Actions     []string
	Observation string
	Terminal    bool
	Reward      float64 // of a terminal state
	Value       float64 // running estimate
	Visits      int
}
