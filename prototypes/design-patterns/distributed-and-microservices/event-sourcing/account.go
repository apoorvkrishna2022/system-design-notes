package main

import "errors"

// Account is never stored. It is a fold over its events.
type Account struct{ Balance, Version int }

func (a Account) Apply(e Event) Account {
	switch e.Kind {
	case Deposited:
		a.Balance += e.Paise
	case Withdrawn:
		a.Balance -= e.Paise
	}
	a.Version = e.Version
	return a
}

// Rehydrate starts from a snapshot (zero value = none) and replays the rest.
func Rehydrate(s *EventStore, id string, snapshot Account) (Account, int) {
	events := s.Load(id, snapshot.Version)
	for _, e := range events {
		snapshot = snapshot.Apply(e)
	}
	return snapshot, len(events)
}

// Withdraw decides from current state, then appends; on conflict it re-reads
// and decides again.
func Withdraw(s *EventStore, id string, paise int) error {
	for {
		a, _ := Rehydrate(s, id, Account{})
		if a.Balance < paise {
			return ErrInsufficient
		}
		err := s.Append(id, a.Version, Event{Kind: Withdrawn, Paise: paise})
		if !errors.Is(err, ErrConflict) {
			return err
		}
	}
}
