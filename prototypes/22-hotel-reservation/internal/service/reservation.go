// Package service holds the business logic. It knows storage only through the
// interfaces in package repository.
package service

import (
	"errors"
	"fmt"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/repository"
)

// Reservations owns reservations and inventory (one database, so they change
// atomically). Payment is a separate service, tied in with a saga.
type Reservations struct {
	store    repository.Store
	payments *Payments
	rates    Rates
	Strategy Strategy
	// failpoints for the demo and tests
	Compensate     bool // false = forget to undo (the bad design)
	CrashAfterHold bool
}

func NewReservations(store repository.Store, payments *Payments, strategy Strategy) *Reservations {
	return &Reservations{store: store, payments: payments, Strategy: strategy, Compensate: true}
}

// Prepopulate is the daily CRON job that creates rows for future dates.
func (s *Reservations) Prepopulate(hotel, roomType string, total, overPct int, nights []string) error {
	u := s.store.Begin(hotel)
	defer u.Rollback()
	for _, date := range nights {
		err := u.Inventory().Create(domain.Inventory{Hotel: hotel, RoomType: roomType, Date: date, Total: total, OverPct: overPct})
		if err != nil && !errors.Is(err, domain.ErrDuplicate) {
			return err
		}
	}
	return u.Commit()
}

// Book runs the saga: (1) local tx: insert pending reservation + hold rooms,
// (2) charge the card in the payment service, (3) local tx: mark paid.
// If (2) fails, run the compensation for (1).
func (s *Reservations) Book(req domain.Request) (res domain.Reservation, duplicate bool, err error) {
	nights, err := domain.Nights(req.Start, req.End)
	if err != nil {
		return res, false, err
	}
	if req.ID == "" || req.Count < 1 {
		return res, false, fmt.Errorf("%w: need reservationID and roomCount >= 1", domain.ErrBadRequest)
	}
	res = domain.Reservation{Request: req, Status: domain.Pending}
	res.Card = "" // never store card data
	days, err := s.Quote(req.Hotel, req.RoomType, nights)
	if err != nil {
		return res, false, err
	}
	for _, d := range days {
		res.Total += d.Price * req.Count
	}

	// Step 1. The unique primary key on reservation_id is the idempotency guard:
	// it is inserted FIRST, so a second click waits on that row and then fails
	// without touching inventory.
	err = withRetry(s.store, req.Hotel, nil, func(u repository.UnitOfWork) error {
		if err := u.Reservations().Insert(res); err != nil {
			return err
		}
		return s.Strategy.Reserve(u.Inventory(), Stay{req.Hotel, req.RoomType, nights, req.Count}, 0)
	})
	if errors.Is(err, domain.ErrDuplicate) {
		old, err := s.store.Reservation(req.ID)
		if err == nil && !old.SameBooking(req) {
			err = domain.ErrKeyReused
		}
		return old, true, err
	}
	if errors.Is(err, domain.ErrCheck) {
		err = fmt.Errorf("%w (%v)", domain.ErrNoRooms, err)
	}
	if err != nil {
		return res, false, err
	}
	if s.CrashAfterHold {
		return res, false, domain.ErrCrashedHere
	}

	// Step 2: another service, another database: no shared transaction.
	if payErr := s.payments.Charge(req.ID, res.Total, req.Card); payErr != nil {
		if s.Compensate {
			if res, err = s.Transition(req.ID, domain.Rejected); err != nil {
				return res, false, err
			}
		}
		return res, false, payErr
	}
	// Step 3.
	res, err = s.Transition(req.ID, domain.Paid)
	if err != nil {
		// e.g. the guest cancelled while we were charging: give the money back.
		s.payments.Refund(req.ID)
	}
	return res, false, err
}

// Transition moves a reservation through the state machine. Leaving the states
// that hold inventory releases the rooms in the SAME transaction.
func (s *Reservations) Transition(id string, to domain.Status) (domain.Reservation, error) {
	res, err := s.store.Reservation(id) // to learn the hotel (sharding key)
	if err != nil {
		return res, err
	}
	err = withRetry(s.store, res.Hotel, nil, func(u repository.UnitOfWork) error {
		if res, err = u.Reservations().GetForUpdate(id); err != nil {
			return err
		}
		if res.Status == to {
			return nil // already done: retries are harmless
		}
		if !res.Status.CanBecome(to) {
			return fmt.Errorf("%w: cannot go from %s to %s", domain.ErrBadRequest, res.Status, to)
		}
		res.Status = to
		if err := u.Reservations().Save(res); err != nil {
			return err
		}
		if to == domain.Paid {
			return nil
		}
		return release(u.Inventory(), res)
	})
	return res, err
}

// release is the reverse of Reserve, for cancellation and compensation.
func release(inv repository.InventoryRepository, res domain.Reservation) error {
	nights, err := domain.Nights(res.Start, res.End)
	if err != nil {
		return err
	}
	for _, date := range nights {
		cur, err := inv.GetForUpdate(res.Hotel, res.RoomType, date)
		if err != nil {
			return err
		}
		cur.Reserved -= res.Count
		cur.Version++
		if err := inv.Save(cur); err != nil {
			return err
		}
	}
	return nil
}

// Cancel releases the rooms and refunds if money was taken. Idempotent.
func (s *Reservations) Cancel(id string) (domain.Reservation, error) {
	res, err := s.store.Reservation(id)
	if err != nil {
		return res, err
	}
	switch res.Status {
	case domain.Paid, domain.Refunded:
		s.payments.Refund(id)
		return s.Transition(id, domain.Refunded)
	case domain.Pending:
		res, err = s.Transition(id, domain.Canceled)
		if err == nil {
			// The card may already be charged (crash before "paid"); refunding
			// a charge that does not exist does nothing.
			s.payments.Refund(id)
		}
		return res, err
	}
	return res, nil
}

func (s *Reservations) Get(id string) (domain.Reservation, error) { return s.store.Reservation(id) }

func (s *Reservations) History(guest string) ([]domain.Reservation, error) {
	all, err := s.store.Reservations()
	out := []domain.Reservation{}
	for _, r := range all {
		if r.Guest == guest {
			out = append(out, r)
		}
	}
	return out, err
}

// Recover finishes sagas interrupted by a crash. The payment service is the
// source of truth for "was money taken?": if yes roll forward, else undo.
// (Run it for sagas old enough to be dead, not ones still in flight.)
func (s *Reservations) Recover() (forward, undone int, err error) {
	all, err := s.store.Reservations()
	if err != nil {
		return 0, 0, err
	}
	for _, r := range all {
		if r.Status != domain.Pending {
			continue
		}
		to := domain.Rejected
		if s.payments.Charged(r.ID) {
			to = domain.Paid
			forward++
		} else {
			undone++
		}
		if _, err := s.Transition(r.ID, to); err != nil {
			return forward, undone, err
		}
	}
	return forward, undone, nil
}

type DayInfo struct {
	Date      string `json:"date"`
	Available int    `json:"available"`
	Price     int    `json:"price"`
}

// Quote reads availability and price from the database.
func (s *Reservations) Quote(hotel, roomType string, nights []string) ([]DayInfo, error) {
	u := s.store.Begin(hotel)
	defer u.Rollback()
	var out []DayInfo
	for _, d := range nights {
		inv, err := u.Inventory().Get(hotel, roomType, d)
		if err != nil {
			return nil, err
		}
		out = append(out, DayInfo{d, inv.Available(), s.rates.Price(d, inv)})
	}
	return out, nil
}
