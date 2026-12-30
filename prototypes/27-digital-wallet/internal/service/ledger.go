package service

// The event-sourced write side: a single writer orders commands, persists the
// resulting events, applies them and publishes them to read models.

import (
	"sync"

	"prototypes/27-digital-wallet/internal/domain"
	"prototypes/27-digital-wallet/internal/repository"
)

// Ledger is the command processor.
type Ledger struct {
	mu     sync.Mutex // serialises commands: this is the FIFO command queue
	events repository.EventRepository
	snaps  repository.SnapshotRepository
	state  *domain.State
	views  []*ReadModel
}

// NewLedger recovers state from the latest snapshot plus the events after it,
// and reports how many events had to be replayed.
func NewLedger(events repository.EventRepository, snaps repository.SnapshotRepository) (*Ledger, int, error) {
	state, err := snaps.Load()
	if err != nil {
		return nil, 0, err
	}
	all := events.All()
	replayed := len(all) - int(state.Seq)
	state.Replay(all, ^uint64(0))
	return &Ledger{events: events, snaps: snaps, state: state}, replayed, nil
}

// Execute processes a batch of commands with one durable write (group commit).
// It returns one error per command, plus a storage error.
func (l *Ledger) Execute(cmds ...domain.Command) ([]error, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	errs := make([]error, len(cmds))
	var batch []domain.Event
	// Each command is validated against the state including earlier ones in the
	// batch. If the write then fails, the state is rebuilt from the log.
	for i, c := range cmds {
		e, err := l.state.Handle(c)
		if errs[i] = err; e != nil {
			l.state.Apply(*e)
			batch = append(batch, *e)
		}
	}
	if len(batch) == 0 {
		return errs, nil
	}
	if err := l.events.Append(batch...); err != nil {
		l.state = domain.NewState().Replay(l.events.All(), ^uint64(0))
		return errs, err
	}
	for _, v := range l.views {
		for _, e := range batch {
			v.in <- e
		}
	}
	return errs, nil
}

// Subscribe attaches a read model, first catching it up with history.
func (l *Ledger) Subscribe(v *ReadModel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, e := range l.events.All() {
		v.in <- e
	}
	l.views = append(l.views, v)
}

// Snapshot saves the current state.
func (l *Ledger) Snapshot() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.snaps.Save(l.state)
}

// BalanceAt answers "what was the balance after event seq?" by replaying.
func (l *Ledger) BalanceAt(account string, seq uint64) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return domain.NewState().Replay(l.events.All(), seq).Balances[account]
}

// Fingerprint returns the sequence number and hash of the write-side state.
func (l *Ledger) Fingerprint() (seq, hash uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state.Seq, l.state.Hash()
}
