// Package domain holds votes and panel decisions.
package domain

// Item is a reply with its human label.
type Item struct {
	ID     string
	Output string
	Defect bool
}

// Vote is one judge's opinion. Abstain covers errors and unreadable replies: a
// missing vote is never counted as "fine".
type Vote string

const (
	Flag    Vote = "defect"
	Clean   Vote = "clean"
	Abstain Vote = "abstain"
)

// Decision is what the panel concludes. Escalate means "ask a human".
type Decision string

const (
	DecideFlag  Decision = "defect"
	DecideClean Decision = "clean"
	Escalate    Decision = "escalate"
)

// Member describes one judge of a panel. In a real panel the members should
// differ in model family or at least in prompt and evidence.
type Member struct {
	Name   string
	System string
}
