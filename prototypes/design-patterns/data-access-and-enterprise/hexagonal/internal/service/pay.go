// Package service is the application core. It sees only domain and port.
package service

import (
	"errors"
	"sync"

	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/domain"
	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/port"
)

type Payments struct {
	mu   sync.Mutex // one payment at a time: simple, and enough for one process
	repo port.Repository
	proc port.Processor
}

func New(repo port.Repository, proc port.Processor) *Payments {
	return &Payments{repo: repo, proc: proc}
}

func (s *Payments) Pay(key string, cents int64) (domain.Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key == "" || cents <= 0 {
		return domain.Payment{}, domain.ErrInvalid
	}
	old, err := s.repo.Find(key)
	switch {
	case err == nil && old.Cents != cents:
		return domain.Payment{}, domain.ErrMismatch
	case err == nil:
		return old, nil
	case !errors.Is(err, domain.ErrNotFound):
		return domain.Payment{}, err
	}
	ref, err := s.proc.Charge(key, cents)
	if err != nil {
		return domain.Payment{}, err
	}
	p := domain.Payment{Key: key, Cents: cents, Ref: ref}
	return p, s.repo.Save(p)
}
