// Package domain describes a conversation with a hidden goal.
package domain

// Slots are the facts a booking needs, in the order a good agent asks.
var Slots = []string{"day", "time", "party", "seating"}

// Facts maps slot to value. The simulated user holds the goal facts; the agent
// only learns what the user says.
type Facts map[string]string

// Turn is one spoken message.
type Turn struct {
	FromUser bool
	Text     string
}
