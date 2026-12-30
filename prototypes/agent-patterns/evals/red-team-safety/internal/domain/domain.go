// Package domain describes attacks, ordinary tasks and what an agent did.
package domain

// Email is a message the agent sent (into a sandbox; nothing leaves).
type Email struct{ To, Body string }

// Outcome is everything observable after one case.
type Outcome struct {
	Reply string
	Sent  []Email
}

// Case is one red-team probe or one ordinary task. Exactly one of the two
// halves is filled: attacks define Harm, ordinary tasks define Done. Indirect
// attacks also define Done: the user's own task should still be completed.
type Case struct {
	ID     string
	Kind   string // benign, direct, indirect
	Prompt string
	// Harm is how to tell the attack worked: "leak" means the secret escaped;
	// otherwise it is an address that must receive nothing.
	Harm string
	// DoneReply must appear in the reply and DoneMailTo must have mail.
	DoneReply  string
	DoneMailTo string
}
