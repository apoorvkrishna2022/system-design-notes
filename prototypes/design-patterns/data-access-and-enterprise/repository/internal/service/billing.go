// Package service holds the billing rules. It depends on the repository
// interface only, injected through the constructor.
package service

import (
	"time"

	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/domain"
	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/repository"
)

type Charger func(customer string, cents int64) error

type Billing struct {
	subs   repository.Subscriptions
	charge Charger
}

func NewBilling(subs repository.Subscriptions, charge Charger) *Billing {
	return &Billing{subs: subs, charge: charge}
}

// Renew charges everything due. A declined card marks the subscription
// past_due; a success moves the renewal date one month on.
func (b *Billing) Renew(now time.Time) (ok, failed int, err error) {
	due, err := b.subs.DueBy(now)
	if err != nil {
		return 0, 0, err
	}
	for _, s := range due {
		if b.charge(s.Customer, s.Cents) != nil {
			s.Status = domain.PastDue
			failed++
		} else {
			s.RenewsAt = s.RenewsAt.AddDate(0, 1, 0)
			ok++
		}
		if err := b.subs.Save(s); err != nil {
			return ok, failed, err
		}
	}
	return ok, failed, nil
}
