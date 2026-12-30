package main

import (
	"errors"
	"fmt"
)

// The service declares what it needs as small interfaces. It does not know who
// implements them.
type OrderRepo interface {
	Save(id string, paise int64) error
}
type Mailer interface{ Send(to, body string) }

type OrderService struct {
	repo OrderRepo
	mail Mailer
}

// NewOrderService is constructor injection: dependencies are visible in the
// signature and cannot be forgotten.
func NewOrderService(r OrderRepo, m Mailer) *OrderService { return &OrderService{r, m} }

var ErrAmount = errors.New("amount must be positive")

func (s *OrderService) Place(id, email string, paise int64) error {
	if paise <= 0 {
		return ErrAmount
	}
	if err := s.repo.Save(id, paise); err != nil {
		return fmt.Errorf("save order: %w", err) // no mail if not saved
	}
	s.mail.Send(email, "order "+id+" confirmed")
	return nil
}

// MemRepo stands in for a SQL-backed repository.
type MemRepo struct {
	rows map[string]int64
	down bool
}

func NewMemRepo() *MemRepo { return &MemRepo{rows: map[string]int64{}} }

func (r *MemRepo) Save(id string, p int64) error {
	if r.down {
		return errors.New("database unavailable")
	}
	r.rows[id] = p
	return nil
}

// Outbox stands in for an SMTP client; it records what would be sent.
type Outbox struct{ sent []string }

func NewOutbox() *Outbox { return &Outbox{} }

func (o *Outbox) Send(to, body string) { o.sent = append(o.sent, to+": "+body) }

// ---- WITHOUT: dependencies are hidden globals. ----

var (
	prodDB   = NewMemRepo()
	prodMail = NewOutbox()
)

// placeWithout cannot be tested without touching "production".
func placeWithout(id, email string, paise int64) {
	_ = prodDB.Save(id, paise)
	prodMail.Send(email, "order "+id+" confirmed")
}
