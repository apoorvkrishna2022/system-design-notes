// Package repository presents stored subscriptions as if they were an
// in-memory collection. Callers ask domain questions (DueBy), not storage ones.
package repository

import (
	"time"

	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/domain"
)

type Subscriptions interface {
	Get(id string) (domain.Subscription, error)
	Save(s domain.Subscription) error
	DueBy(now time.Time) ([]domain.Subscription, error)
}
