// Package domain holds the business types. It imports no other layer.
package domain

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("subscription not found")

type Status string

const (
	Active  Status = "active"
	PastDue Status = "past_due"
)

type Subscription struct {
	ID       string
	Customer string
	Cents    int64
	RenewsAt time.Time
	Status   Status
}

// Due reports whether the subscription must be charged at time now.
func (s Subscription) Due(now time.Time) bool {
	return s.Status == Active && !s.RenewsAt.After(now)
}
