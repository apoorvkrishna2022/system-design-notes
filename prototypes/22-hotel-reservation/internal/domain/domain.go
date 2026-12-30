// Package domain holds the entities and rules of the hotel system. It imports no
// other layer.
package domain

import (
	"errors"
	"fmt"
	"time"
)

type Hotel struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	RoomTypes []string `json:"roomTypes"`
}

// Inventory is a row of room_type_inventory: one per (hotel, room type, date).
// Guests book a room TYPE; the room number is assigned at check-in.
type Inventory struct {
	Hotel    string `json:"hotel_id"`
	RoomType string `json:"room_type_id"`
	Date     string `json:"date"`
	Total    int    `json:"total_inventory"`
	Reserved int    `json:"total_reserved"`
	OverPct  int    `json:"overbook_pct"` // 10 means sell up to 110%
	Version  int    `json:"version"`      // bumped on every write (optimistic locking)
}

// Limit is the most rooms we are willing to sell. Integer maths on purpose:
// floating point would make 100*1.1 = 110.00000000000001.
func (i Inventory) Limit() int     { return i.Total * (100 + i.OverPct) / 100 }
func (i Inventory) Available() int { return i.Limit() - i.Reserved }

// InventoryKey names one inventory row, and its cache entry.
func InventoryKey(hotel, roomType, date string) string {
	return "inv/" + hotel + "/" + roomType + "/" + date
}

type Status string

// State machine of a reservation.
const (
	Pending  Status = "pending"
	Paid     Status = "paid"
	Rejected Status = "rejected"
	Canceled Status = "canceled"
	Refunded Status = "refunded"
)

var transitions = map[Status][]Status{Pending: {Paid, Rejected, Canceled}, Paid: {Refunded}}

func (s Status) CanBecome(to Status) bool {
	for _, t := range transitions[s] {
		if t == to {
			return true
		}
	}
	return false
}

type Request struct {
	ID       string `json:"reservationID"` // idempotency key, issued before the user clicks
	Hotel    string `json:"hotelID"`
	RoomType string `json:"roomTypeID"`
	Start    string `json:"startDate"`
	End      string `json:"endDate"`
	Count    int    `json:"roomCount"`
	Guest    string `json:"guestID"`
	Card     string `json:"card,omitempty"` // "declined" makes payment fail
}

type Reservation struct {
	Request
	Status Status `json:"status"`
	Total  int    `json:"total"`
}

// SameBooking reports whether two requests ask for the same thing.
func (r Request) SameBooking(o Request) bool {
	r.Card, o.Card = "", ""
	return r == o
}

var (
	ErrNotFound    = errors.New("not found")
	ErrBadRequest  = errors.New("bad request")
	ErrNoRooms     = errors.New("not enough rooms")
	ErrNoSuchDay   = errors.New("no inventory for that hotel/room type/date")
	ErrCheck       = errors.New("CHECK constraint check_room_count violated")
	ErrConflict    = errors.New("version conflict")
	ErrDeadlock    = errors.New("deadlock: transaction must be retried")
	ErrDuplicate   = errors.New("duplicate primary key")
	ErrKeyReused   = errors.New("reservationID was already used for a different request")
	ErrDeclined    = errors.New("payment declined")
	ErrCrashedHere = errors.New("simulated crash of the orchestrator")
)

// Nights expands [start, end): the check-out day is not a night.
func Nights(start, end string) ([]string, error) {
	a, err1 := time.Parse(time.DateOnly, start)
	b, err2 := time.Parse(time.DateOnly, end)
	if err1 != nil || err2 != nil || !b.After(a) || b.Sub(a) > 30*24*time.Hour {
		return nil, fmt.Errorf("%w: date range %q..%q (YYYY-MM-DD, 1-30 nights)", ErrBadRequest, start, end)
	}
	var out []string
	for d := a; d.Before(b); d = d.AddDate(0, 0, 1) {
		out = append(out, d.Format(time.DateOnly))
	}
	return out, nil
}
