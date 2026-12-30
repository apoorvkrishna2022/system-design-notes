package main

// Event is one change to an account. Seq starts at 1 and is assigned per
// account by the producer.
type Event struct {
	Account string
	Seq     int
	Kind    string // open, deposit, withdraw
	Cents   int
}

type stream struct {
	next int
	held map[int]Event
}

// Resequencer releases events of each account in Seq order. Accounts are
// independent, so a gap in one never delays another.
type Resequencer struct {
	streams map[string]*stream
	maxHeld int
	Gaps    []string // accounts where a missing event was given up on
}

func New(maxHeld int) *Resequencer {
	return &Resequencer{streams: map[string]*stream{}, maxHeld: maxHeld}
}

// Push accepts one event and returns those that are now deliverable.
func (r *Resequencer) Push(e Event) []Event {
	s := r.streams[e.Account]
	if s == nil {
		s = &stream{next: 1, held: map[int]Event{}}
		r.streams[e.Account] = s
	}
	if e.Seq < s.next {
		return nil // already released: a duplicate, or too late
	}
	s.held[e.Seq] = e
	out := s.release()
	if len(s.held) > r.maxHeld {
		// The buffer must be bounded. Skip to the oldest held event and
		// report the gap so that someone can reconcile.
		oldest := 0
		for seq := range s.held {
			if oldest == 0 || seq < oldest {
				oldest = seq
			}
		}
		r.Gaps = append(r.Gaps, e.Account)
		s.next = oldest
		out = append(out, s.release()...)
	}
	return out
}

func (s *stream) release() (out []Event) {
	for {
		e, ok := s.held[s.next]
		if !ok {
			return out
		}
		delete(s.held, s.next)
		s.next++
		out = append(out, e)
	}
}
