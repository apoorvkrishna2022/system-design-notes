package domain

// Event sourcing. A command is a request and may be rejected; an event is a fact
// that happened. The state machine turns commands into events and applies events
// to balances. It must be deterministic: no clock, no randomness, no I/O. Then
// replaying the same events always rebuilds the same state, which is what makes
// every historical balance auditable.

import (
	"fmt"
	"maps"
	"slices"

	"prototypes/27-digital-wallet/internal/fnv"
)

// Command asks for money to move. An empty From is a deposit from outside.
type Command struct {
	TxID   string `json:"transaction_id"`
	From   string `json:"from_account"`
	To     string `json:"to_account"`
	Amount int64  `json:"amount_cents"`
}

// Event records an accepted transfer. Both sides live in one event, so a crash
// can never persist only half of it.
type Event struct {
	Seq    uint64 `json:"seq"`
	TxID   string `json:"tx"`
	From   string `json:"from,omitempty"`
	To     string `json:"to"`
	Amount int64  `json:"amount"`
}

// State is derived data: it can always be thrown away and rebuilt from events.
type State struct {
	Balances map[string]int64   `json:"balances"`
	Seen     map[string]Command `json:"seen"` // tx id -> what it did (idempotency)
	Seq      uint64             `json:"seq"`  // last applied event
}

// NewState returns an empty state.
func NewState() *State {
	return &State{Balances: map[string]int64{}, Seen: map[string]Command{}}
}

// Handle validates a command against the state. It returns the event to persist,
// or nil if this transaction was already processed. The same id with a different
// transfer is an error, not a retry.
func (s *State) Handle(c Command) (*Event, error) {
	if done, ok := s.Seen[c.TxID]; ok {
		if done != c {
			return nil, ErrReused
		}
		return nil, nil
	}
	switch {
	case c.TxID == "" || c.To == "" || c.From == c.To:
		return nil, fmt.Errorf("%w: need transaction_id and two different accounts", ErrInvalid)
	case c.Amount <= 0 || c.Amount > 1e15:
		return nil, fmt.Errorf("%w: amount out of range", ErrInvalid)
	case c.From != "" && s.Balances[c.From] < c.Amount:
		return nil, ErrFunds
	}
	return &Event{Seq: s.Seq + 1, TxID: c.TxID, From: c.From, To: c.To, Amount: c.Amount}, nil
}

// Apply folds one event into the state. It never fails and never decides
// anything: the event already happened.
func (s *State) Apply(e Event) {
	if e.From != "" {
		s.Balances[e.From] -= e.Amount
	}
	s.Balances[e.To] += e.Amount
	s.Seen[e.TxID] = Command{TxID: e.TxID, From: e.From, To: e.To, Amount: e.Amount}
	s.Seq = e.Seq
}

// Replay applies the events after s.Seq, up to and including upTo.
func (s *State) Replay(events []Event, upTo uint64) *State {
	for _, e := range events {
		if e.Seq > s.Seq && e.Seq <= upTo {
			s.Apply(e)
		}
	}
	return s
}

// Hash fingerprints the balances so replicas and replays can be compared.
func (s *State) Hash() uint64 {
	var h uint64 = 1
	for _, k := range slices.Sorted(maps.Keys(s.Balances)) {
		h = h*31 + fnv.Sum64(fmt.Sprintf("%s=%d;", k, s.Balances[k]))
	}
	return h
}
