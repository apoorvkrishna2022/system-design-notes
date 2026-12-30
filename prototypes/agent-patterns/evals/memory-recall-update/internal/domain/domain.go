// Package domain holds the memory benchmark's types. It imports no other layer.
package domain

// Key names one fact slot, for example ana/city.
type Key struct{ Subject, Attribute string }

func (k Key) String() string { return k.Subject + "/" + k.Attribute }

// Op is one change the conversation asks of memory: set a value or forget it.
type Op struct {
	Key    Key
	Value  string
	Forget bool
}

// Session is one past conversation and the changes it should cause (gold).
type Session struct {
	ID   int
	Text string
	Gold []Op
}

// Question categories, following the abilities LongMemEval tests, plus forget.
const (
	Extraction   = "extraction"
	MultiSession = "multi-session"
	Update       = "knowledge-update"
	Temporal     = "temporal"
	Abstention   = "abstention"
	Forgetting   = "forget"
)

// Unknown is the only right answer when memory does not hold the fact.
const Unknown = "unknown"

// Question is one probe. Previous asks for the value before the latest one.
type Question struct {
	Category string
	Text     string
	Keys     []Key
	Previous bool
	Want     string
	Outdated []string // values that are wrong because they are old or deleted
}
