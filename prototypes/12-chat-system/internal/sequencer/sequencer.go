// Package sequencer gives every channel one lock, so that "assign the next
// message id" and "copy it into the members' inboxes" happen for one message at
// a time. Without it two concurrent sends could reach an inbox in the order 6,5.
//
// In production the same effect comes from routing each channel to one owner
// (a partition of a queue). Different channels never wait for each other.
package sequencer

import "sync"

// Sequencer holds the per-channel locks. Share one among all chat servers.
type Sequencer struct{ locks sync.Map }

// Lock locks a channel and returns the unlock function.
func (s *Sequencer) Lock(channel string) func() {
	v, _ := s.locks.LoadOrStore(channel, &sync.Mutex{})
	m := v.(*sync.Mutex)
	m.Lock()
	return m.Unlock
}
