package service

import (
	"prototypes/22-hotel-reservation/internal/domain"
)

// Two-phase commit, the chapter's other cross-service option. Phase 1
// (prepare): every participant does the work, keeps its locks and promises it
// can commit. Phase 2: the coordinator tells all to commit or abort. A prepared
// participant may not decide alone, so if the coordinator dies between the
// phases its locks stay held and everyone else blocks. A saga commits each step
// immediately and undoes later, which never blocks but exposes in-between states.

// Prepared is a participant's transaction waiting for the verdict.
type Prepared interface {
	Commit() error
	Rollback()
}

type Participant func() (Prepared, error)

// TwoPhaseCommit returns the prepared transactions unfinished if
// coordinatorDies, so the caller can show what stays locked.
func TwoPhaseCommit(parts []Participant, coordinatorDies bool) ([]Prepared, error) {
	var prepared []Prepared
	for _, prepare := range parts { // phase 1
		p, err := prepare()
		if err != nil { // one "no" vote aborts everybody
			for _, q := range prepared {
				q.Rollback()
			}
			return nil, err
		}
		prepared = append(prepared, p)
	}
	if coordinatorDies {
		return prepared, domain.ErrCrashedHere
	}
	for _, p := range prepared { // phase 2
		if err := p.Commit(); err != nil {
			return nil, err
		}
	}
	return nil, nil
}
