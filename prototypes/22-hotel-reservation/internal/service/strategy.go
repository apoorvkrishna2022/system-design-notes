package service

import (
	"time"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/repository"
)

// Stay is what has to be reserved.
type Stay struct {
	Hotel, RoomType string
	Nights          []string
	Count           int
}

// Strategy is one way of keeping concurrent reservations of the same rows
// correct. Reserve runs inside a transaction and adds Count to total_reserved on
// every night. Rows are always visited in date order: two overlapping stays then
// queue behind each other instead of deadlocking.
//
// Think is the gap between reading and writing (network round trips, application
// code): the window in which races happen.
type Strategy interface {
	Name() string
	Reserve(inv repository.InventoryRepository, stay Stay, think time.Duration) error
}

type (
	Naive       struct{} // check, then update: WRONG
	Pessimistic struct{} // SELECT ... FOR UPDATE
	Optimistic  struct{} // version column + retry
	Constraint  struct{} // let the CHECK constraint refuse
)

var Strategies = []Strategy{Naive{}, Pessimistic{}, Optimistic{}, Constraint{}}

func (Naive) Name() string       { return "naive" }
func (Pessimistic) Name() string { return "pessimistic" }
func (Optimistic) Name() string  { return "optimistic" }
func (Constraint) Name() string  { return "constraint" }

type reader func(hotel, roomType, date string) (domain.Inventory, error)

// check is step 1: read every night and make sure there is room.
func check(read reader, s Stay) ([]domain.Inventory, error) {
	rows := make([]domain.Inventory, len(s.Nights))
	for i, date := range s.Nights {
		row, err := read(s.Hotel, s.RoomType, date)
		if err != nil {
			return nil, err
		}
		if row.Available() < s.Count {
			return nil, domain.ErrNoRooms
		}
		rows[i] = row
	}
	return rows, nil
}

// update is step 2. Like `SET total_reserved = total_reserved + n`, it locks the
// row and then works on its CURRENT value. guard can veto using that value.
func update(inv repository.InventoryRepository, s Stay, guard func(i int, cur domain.Inventory) error) error {
	for i, date := range s.Nights {
		cur, err := inv.GetForUpdate(s.Hotel, s.RoomType, date)
		if err != nil {
			return err
		}
		if guard != nil {
			if err := guard(i, cur); err != nil {
				return err
			}
		}
		cur.Reserved += s.Count
		cur.Version++
		if err := inv.Save(cur); err != nil {
			return err // the CHECK constraint fails here
		}
	}
	return nil
}

func (Naive) Reserve(inv repository.InventoryRepository, s Stay, think time.Duration) error {
	if _, err := check(inv.Get, s); err != nil {
		return err
	}
	time.Sleep(think) // someone else can pass the same check now
	return update(inv, s, nil)
}

func (Pessimistic) Reserve(inv repository.InventoryRepository, s Stay, think time.Duration) error {
	if _, err := check(inv.GetForUpdate, s); err != nil {
		return err
	}
	time.Sleep(think) // the rows stay locked: safe, but others wait
	return update(inv, s, nil)
}

func (Optimistic) Reserve(inv repository.InventoryRepository, s Stay, think time.Duration) error {
	seen, err := check(inv.Get, s)
	if err != nil {
		return err
	}
	time.Sleep(think)
	// UPDATE ... WHERE version = <the one we read>
	return update(inv, s, func(i int, cur domain.Inventory) error {
		if cur.Version != seen[i].Version {
			return domain.ErrConflict
		}
		return nil
	})
}

func (Constraint) Reserve(inv repository.InventoryRepository, s Stay, think time.Duration) error {
	for _, date := range s.Nights { // only to report unknown dates
		if _, err := inv.Get(s.Hotel, s.RoomType, date); err != nil {
			return err
		}
	}
	time.Sleep(think)
	return update(inv, s, nil)
}
