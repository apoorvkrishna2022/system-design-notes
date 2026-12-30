package service

import (
	"prototypes/12-chat-system/internal/domain"
)

// Latest as a start cursor means "only new messages": the BAD design with no
// synchronisation, used by the demo to show what gets lost.
const Latest = ^uint64(0)

// Session is one connected device.
type Session struct {
	User, Device string
	chat         *Chat
	wake         chan domain.Frame // capacity 1: many nudges become one
	presence     chan domain.Frame
	cancels      []func()
	sent         uint64 // highest inbox seq written to this connection
}

// Open subscribes a device. since is what the device says it already has; the
// server's stored cursor is used if the device has nothing.
func (c *Chat) Open(user, device string, since uint64) *Session {
	s := &Session{User: user, Device: device, chat: c,
		wake: make(chan domain.Frame, 1), presence: make(chan domain.Frame, 256)}
	// Subscribe BEFORE reading the inbox, so nothing can slip between.
	s.cancels = append(s.cancels, c.Bus.Subscribe(inboxTopic(user), s.wake))
	for _, f := range c.Social.Friends(user) {
		s.cancels = append(s.cancels, c.Bus.Subscribe(presenceTopic(f), s.presence))
	}
	switch {
	case since == Latest:
		s.sent = c.Inbox.LastSeq(user)
	case since == 0:
		s.sent = c.Cursors.Load(user, device)
	default:
		s.sent = since
	}
	return s
}

// Close unsubscribes.
func (s *Session) Close() {
	for _, cancel := range s.cancels {
		cancel()
	}
}

// Ack records that the device has safely stored everything up to seq.
func (s *Session) Ack(seq uint64) { s.chat.Cursors.Save(s.User, s.Device, seq) }

// Pump writes frames to the device until done is closed or a write fails.
//
// There is ONE path for both "live" and "catch up": read the inbox after the
// last seq sent. A wake-up is only a hint to look again. So messages come in
// order, without gaps, even if a hint is lost or arrives twice.
func (s *Session) Pump(done <-chan struct{}, write func(domain.Frame) error) {
	for {
		batch := s.chat.Inbox.After(s.User, s.sent, 100)
		for _, e := range batch {
			if write(domain.Frame{Type: "message", Entry: &e}) != nil {
				return
			}
			s.sent = e.Seq
		}
		if len(batch) > 0 {
			continue // there may be more
		}
		select {
		case <-done:
			return
		case <-s.wake:
		case f := <-s.presence:
			if write(f) != nil {
				return
			}
		}
	}
}
