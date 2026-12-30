package service

import (
	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/repository"
)

// Payments is a separate microservice with its own data. It is idempotent on the
// reservation ID, so a retried charge is not taken twice.
type Payments struct{ repo repository.PaymentRepository }

func NewPayments(repo repository.PaymentRepository) *Payments { return &Payments{repo} }

func (p *Payments) Charge(id string, amount int, card string) error {
	if card == "declined" {
		return domain.ErrDeclined
	}
	p.repo.Record(id, amount)
	return nil
}

func (p *Payments) Refund(id string)       { p.repo.Remove(id) }
func (p *Payments) Charged(id string) bool { return p.repo.Exists(id) }
