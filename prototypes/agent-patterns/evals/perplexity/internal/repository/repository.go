// Package repository stores the training and held-out text.
package repository

// Corpus is the gold data the eval reads. In production this is a versioned
// dataset store; here it is in memory so runs are deterministic.
type Corpus interface {
	Train() []string
	HeldOut() []string
}

// Memory is the in-process implementation.
type Memory struct{}

// NewMemory returns the fixture repository.
func NewMemory() Memory { return Memory{} }

var train = []string{
	"the server returned an error",
	"the server returned a timeout",
	"the client sent a request",
	"the client sent an invalid request",
	"the server is healthy",
	"please try again later",
	"please try again later",
	"please try again later",
}

var heldOut = []string{"the server returned an invalid request", "the client sent a timeout"}

// Train returns the training sentences.
func (Memory) Train() []string { return train }

// HeldOut returns sentences not used for training.
func (Memory) HeldOut() []string { return heldOut }
