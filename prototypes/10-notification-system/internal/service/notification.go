// Package service holds the business logic. It only knows repository
// INTERFACES, which main.go (or a test) injects.
package service

import (
	"errors"
	"fmt"
	"strings"

	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/ratelimit"
	"prototypes/10-notification-system/internal/repository"
)

// Result says what happened to an accepted request.
type Result struct {
	Deliveries []string `json:"deliveries"`
	Skipped    []string `json:"skipped,omitempty"` // and why, e.g. opted out
}

// Notifications is the "notification server": the front door used by trigger
// services. It never talks to a provider; it validates, writes the log,
// enqueues and returns. In production you run many copies behind a load
// balancer.
type Notifications struct {
	Users     repository.UserRepository
	Templates repository.TemplateRepository
	Dedup     repository.DedupRepository
	Log       repository.NotificationLog
	Events    repository.EventRepository
	Limiter   *ratelimit.RateLimiter
	Delivery  *Delivery
}

// Accept runs the pipeline. The ORDER of the steps matters.
func (s *Notifications) Accept(r domain.Request) (Result, error) {
	var res Result

	// 1. Validate.
	tmpl, ok := s.Templates.Template(r.Template)
	if !ok || r.EventID == "" || r.UserID == "" || strings.Contains(r.EventID, "/") {
		return res, fmt.Errorf("%w: need event_id (without '/'), user_id and a known template", domain.ErrBadRequest)
	}
	// 2. Fetch user data (cache first).
	user, ok := s.Users.Get(r.UserID)
	if !ok {
		return res, fmt.Errorf("%w: unknown user %q", domain.ErrBadRequest, r.UserID)
	}
	// 3. Render before claiming the event id, so a bad request can be fixed
	//    and resent with the same id.
	data := map[string]string{"name": user.Name}
	for k, v := range r.Data {
		data[k] = v
	}
	title, err1 := render(tmpl.Title, data)
	body, err2 := render(tmpl.Body, data)
	if err := errors.Join(err1, err2); err != nil {
		return res, fmt.Errorf("%w: %v", domain.ErrBadRequest, err)
	}
	// 4. Deduplicate: claim the event id.
	if !s.Dedup.Claim(r.EventID) {
		s.Events.Record("duplicate_rejected")
		return res, domain.ErrDuplicate
	}
	// Any failure from here on must release the claim, otherwise the caller's
	// retry would be rejected as a duplicate and the message lost.
	accepted := false
	defer func() {
		if !accepted {
			s.Dedup.Release(r.EventID)
		}
	}()
	// 5. Rate limit (after dedup: a duplicate must not use up the budget).
	//    Security codes are exempt; the user is waiting for them.
	if tmpl.Category != "security" && !s.Limiter.Allow(r.UserID) {
		s.Events.Record("rate_limited")
		return res, domain.ErrRateLimited
	}
	// 6. Expand to one delivery per (channel, destination), honouring opt-outs.
	var deliveries []domain.Delivery
	for _, ch := range tmpl.Channels {
		if user.OptOut[tmpl.Category+"/"+string(ch)] {
			res.Skipped = append(res.Skipped, string(ch)+": opted out")
			s.Events.Record("opted_out")
			continue
		}
		for _, to := range destinations(user, ch) {
			deliveries = append(deliveries, domain.Delivery{
				ID: r.EventID + "/" + string(ch) + "/" + to, EventID: r.EventID,
				UserID: user.ID, Channel: ch, To: to, Title: title, Body: body,
			})
		}
	}
	// 7. Make it durable BEFORE acknowledging. After this line we owe delivery.
	if err := s.Log.SaveAccepted(r.EventID, deliveries); err != nil {
		return res, fmt.Errorf("write notification log: %w", err)
	}
	accepted = true
	// 8. Enqueue. If we crash right here, recovery re-enqueues from the log.
	for _, d := range deliveries {
		s.Delivery.Enqueue(d)
		res.Deliveries = append(res.Deliveries, d.ID)
	}
	return res, nil
}

// Recover is run once at start-up: it rebuilds deduplication and re-enqueues
// everything that was accepted but never finished.
func (s *Notifications) Recover() repository.Recovered {
	rec := s.Log.Recover()
	for id := range rec.Events {
		s.Dedup.Claim(id)
	}
	for _, d := range rec.Pending {
		s.Delivery.Enqueue(d)
	}
	return rec
}

func destinations(u domain.User, ch domain.Channel) []string {
	switch ch {
	case domain.SMS:
		if u.Phone != "" {
			return []string{u.Phone}
		}
	case domain.Email:
		if u.Email != "" {
			return []string{u.Email}
		}
	default:
		var out []string
		for _, d := range u.Devices {
			if d.Platform == ch {
				out = append(out, d.Token)
			}
		}
		return out
	}
	return nil
}
