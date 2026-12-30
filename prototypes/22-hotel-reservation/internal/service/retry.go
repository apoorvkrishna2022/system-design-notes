package service

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/repository"
)

// withRetry runs one transaction, re-running it from scratch after a conflict.
// Exponential backoff with random jitter spreads the losers out; without the
// jitter they would all retry at the same instant and collide again.
func withRetry(store repository.Store, hotel string, retries *int, fn func(repository.UnitOfWork) error) error {
	backoff := 100 * time.Microsecond
	for attempt := 1; ; attempt++ {
		u := store.Begin(hotel)
		err := fn(u)
		if err == nil {
			err = u.Commit()
		}
		u.Rollback()
		if !errors.Is(err, domain.ErrConflict) && !errors.Is(err, domain.ErrDeadlock) {
			return err
		}
		if attempt >= 50 {
			return fmt.Errorf("gave up after %d attempts: %w", attempt, err)
		}
		if retries != nil {
			*retries++
		}
		time.Sleep(backoff/2 + rand.N(backoff))
		if backoff < 5*time.Millisecond {
			backoff *= 2
		}
	}
}
