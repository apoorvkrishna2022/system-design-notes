package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/queue"
	"prototypes/10-notification-system/internal/repository"
	"prototypes/10-notification-system/internal/retry"
)

// Provider is a third-party sending service.
type Provider interface {
	Send(d domain.Delivery) error
}

// DeliveryConfig holds everything the workers need.
type DeliveryConfig struct {
	Providers      map[domain.Channel]Provider
	Users          repository.UserRepository
	Status         repository.StatusRepository
	Events         repository.EventRepository
	Log            repository.NotificationLog
	Retry          retry.Policy
	WorkersPerChan int
	SharedQueue    bool // the BAD design: one queue for all channels
}

// Delivery owns the per-channel queues and the workers that drain them.
type Delivery struct {
	DeliveryConfig
	queues map[domain.Channel]*queue.Queue
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewDelivery builds the queues. Call Start to begin consuming.
func NewDelivery(c DeliveryConfig) *Delivery {
	d := &Delivery{DeliveryConfig: c, queues: map[domain.Channel]*queue.Queue{}}
	d.ctx, d.cancel = context.WithCancel(context.Background())
	shared := queue.NewQueue()
	for _, ch := range domain.AllChannels {
		if c.SharedQueue {
			d.queues[ch] = shared
		} else {
			d.queues[ch] = queue.NewQueue()
		}
	}
	return d
}

// Start launches the workers of every channel queue.
func (s *Delivery) Start() {
	for _, ch := range domain.AllChannels {
		for range s.WorkersPerChan {
			s.wg.Go(func() {
				for {
					d, ok := s.queues[ch].Consume(s.ctx)
					if !ok {
						return
					}
					s.deliver(s.queues[ch], d)
				}
			})
		}
	}
}

// Stop halts the workers. Whatever is still queued is dropped from memory,
// exactly as in a crash; only the notification log survives.
func (s *Delivery) Stop() {
	s.cancel()
	s.wg.Wait()
}

// Enqueue puts a delivery on its channel's queue.
func (s *Delivery) Enqueue(d domain.Delivery) {
	s.Status.Set(d.ID, domain.Pending)
	s.queues[d.Channel].Publish(d)
}

// Depth reports how much is queued on a channel: the number to monitor.
func (s *Delivery) Depth(ch domain.Channel) (ready, waitingRetry int) { return s.queues[ch].Depth() }

// Wait blocks until nothing is pending on the channels, or the timeout passes.
func (s *Delivery) Wait(timeout time.Duration, chs ...domain.Channel) bool {
	deadline := time.Now().Add(timeout)
	for s.Status.Pending(chs...) > 0 {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
	return true
}

func (s *Delivery) deliver(q *queue.Queue, d domain.Delivery) {
	d.Attempts++
	err := s.Providers[d.Channel].Send(d)
	switch {
	case err == nil:
		s.Events.Record("sent")
		s.finish(d, domain.Sent) // last, so a waiter sees the count too

	case errors.Is(err, domain.ErrUnregistered):
		// Permanent: forget the token so we never try it again.
		if d.Channel == domain.IOSPush || d.Channel == domain.AndroidPush {
			removeDevice(s.Users, d.UserID, d.To)
			s.Events.Record("token_removed")
		}
		s.deadLetter(d, err)

	case d.Attempts >= s.Retry.MaxAttempts:
		s.deadLetter(d, err)

	default:
		// Transient, including a lost reply. Retrying may duplicate, but not
		// retrying may lose the message: this is AT-LEAST-ONCE delivery.
		s.Events.Record("retry")
		var throttled *domain.ThrottledError
		var retryAfter time.Duration
		if errors.As(err, &throttled) {
			retryAfter = throttled.RetryAfter
		}
		q.PublishAfter(d, s.Retry.Delay(d.Attempts, retryAfter))
	}
}

func (s *Delivery) finish(d domain.Delivery, status domain.Status) {
	// If we crash after Send but before this record, recovery sends it again.
	// That window cannot be closed without the provider's help.
	if err := s.Log.MarkDone(d.ID, status); err != nil {
		s.Events.Record("log_write_failed")
	}
	s.Status.Set(d.ID, status)
}

func (s *Delivery) deadLetter(d domain.Delivery, reason error) {
	s.Events.Record("dead_lettered")
	s.Status.AddDeadLetter(domain.DeadLetter{Delivery: d, Reason: reason.Error()})
	s.finish(d, domain.Dead) // last, so a waiter sees the dead letter too
}
