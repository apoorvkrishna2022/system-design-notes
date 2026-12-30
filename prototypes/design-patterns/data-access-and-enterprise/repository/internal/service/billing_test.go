package service

import (
	"errors"
	"testing"
	"time"

	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/domain"
	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/repository"
)

// The business rule is tested with no disk, no database, no network.
func TestRenew(t *testing.T) {
	now := time.Date(2030, 1, 15, 0, 0, 0, 0, time.UTC)
	repo := repository.NewMemory()
	repo.Save(domain.Subscription{ID: "1", Customer: "good", RenewsAt: now, Status: domain.Active})
	repo.Save(domain.Subscription{ID: "2", Customer: "bad", RenewsAt: now, Status: domain.Active})
	b := NewBilling(repo, func(c string, _ int64) error {
		if c == "bad" {
			return errors.New("declined")
		}
		return nil
	})
	ok, failed, err := b.Renew(now)
	if ok != 1 || failed != 1 || err != nil {
		t.Fatal(ok, failed, err)
	}
	if ok, failed, _ = b.Renew(now); ok+failed != 0 {
		t.Fatal("second run charged again")
	}
	s, _ := repo.Get("2")
	if s.Status != domain.PastDue {
		t.Fatal("declined card not marked past_due")
	}
}
