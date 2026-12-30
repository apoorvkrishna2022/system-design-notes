package service

import (
	"time"

	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/ratelimit"
	"prototypes/10-notification-system/internal/repository"
	"prototypes/10-notification-system/internal/retry"
)

// Options are the repositories and settings a running system needs.
type Options struct {
	Users          repository.UserRepository
	Log            repository.NotificationLog
	Dedup          repository.DedupRepository // nil: atomic, 24h
	Providers      map[domain.Channel]Provider
	WorkersPerChan int
	Retry          retry.Policy
	RatePerSec     float64
	Burst          int
	SharedQueue    bool
}

// New wires the services together, recovers from the log, and returns a system
// whose workers are not yet running (call Delivery.Start).
func New(o Options) (*Notifications, repository.Recovered) {
	if o.Dedup == nil {
		o.Dedup = repository.NewAtomicDedup(100000, 24*time.Hour)
	}
	events := repository.NewMemoryEvents()
	d := NewDelivery(DeliveryConfig{
		Providers: o.Providers, Users: o.Users, Status: repository.NewMemoryStatus(), Events: events,
		Log: o.Log, Retry: o.Retry, WorkersPerChan: o.WorkersPerChan, SharedQueue: o.SharedQueue,
	})
	n := &Notifications{
		Users: o.Users, Templates: repository.DefaultTemplates(), Dedup: o.Dedup, Log: o.Log,
		Events: events, Limiter: ratelimit.NewRateLimiter(o.RatePerSec, o.Burst, time.Now), Delivery: d,
	}
	return n, n.Recover()
}

// Close stops the workers and closes the log.
func (s *Notifications) Close() {
	s.Delivery.Stop()
	s.Log.Close()
}
