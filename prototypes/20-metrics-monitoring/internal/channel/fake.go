// Package channel holds fake notification providers (email, pager, webhook in
// production).
package channel

import (
	"fmt"
	"slices"
	"sync"

	"prototypes/20-metrics-monitoring/internal/domain"
)

// Fake records messages and can fail on demand.
type Fake struct {
	ID   string
	Fail int // fail this many sends

	mu   sync.Mutex
	sent []domain.Notification
}

func (f *Fake) Name() string { return f.ID }

func (f *Fake) Send(n domain.Notification) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Fail > 0 {
		f.Fail--
		return fmt.Errorf("%s: 503 service unavailable", f.ID)
	}
	n.Done = true
	f.sent = append(f.sent, n)
	return nil
}

// Sent returns everything delivered so far.
func (f *Fake) Sent() []domain.Notification {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.sent)
}
