// Package domain describes a shared conversation.
package domain

// Turn is one utterance everyone can read.
type Turn struct{ Speaker, Text string }
