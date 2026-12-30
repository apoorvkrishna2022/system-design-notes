package repository

import (
	"encoding/json"
	"errors"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/txdb"
)

// TxStore implements Store on one txdb database (one MySQL instance).
type TxStore struct{ DB *txdb.DB }

// RoomCountCheck is `CHECK (total_reserved <= total_inventory * 110%)` (plus
// non-negative). The chapter writes total_inventory - total_reserved >= 0, which
// would forbid overbooking, so the allowance is included here.
func RoomCountCheck(key string, raw []byte) error {
	var i domain.Inventory
	if len(key) < 4 || key[:4] != "inv/" {
		return nil
	}
	if err := json.Unmarshal(raw, &i); err != nil {
		return err
	}
	if i.Reserved < 0 || i.Reserved > i.Limit() {
		return domain.ErrCheck
	}
	return nil
}

// translate turns database errors into domain errors, so services never depend
// on which database is underneath.
func translate(err error) error {
	switch {
	case errors.Is(err, txdb.ErrDuplicateKey):
		return domain.ErrDuplicate
	case errors.Is(err, txdb.ErrDeadlock):
		return domain.ErrDeadlock
	}
	return err
}

type unit struct{ tx *txdb.Tx }

func (s TxStore) Begin(string) UnitOfWork          { return unit{s.DB.Begin()} }
func (u unit) Commit() error                       { return u.tx.Commit() }
func (u unit) Rollback()                           { u.tx.Rollback() }
func (u unit) Inventory() InventoryRepository      { return inventoryTable{u.tx} }
func (u unit) Reservations() ReservationRepository { return reservationTable{u.tx} }

type inventoryTable struct{ tx *txdb.Tx }

func (t inventoryTable) Get(hotel, roomType, date string) (i domain.Inventory, err error) {
	if !t.tx.Get(domain.InventoryKey(hotel, roomType, date), &i) {
		err = domain.ErrNoSuchDay
	}
	return i, err
}

func (t inventoryTable) GetForUpdate(hotel, roomType, date string) (i domain.Inventory, err error) {
	found, err := t.tx.GetForUpdate(domain.InventoryKey(hotel, roomType, date), &i)
	if err == nil && !found {
		err = domain.ErrNoSuchDay
	}
	return i, translate(err)
}

func (t inventoryTable) Create(i domain.Inventory) error {
	return translate(t.tx.Insert(domain.InventoryKey(i.Hotel, i.RoomType, i.Date), i))
}

func (t inventoryTable) Save(i domain.Inventory) error {
	return translate(t.tx.Put(domain.InventoryKey(i.Hotel, i.RoomType, i.Date), i))
}

type reservationTable struct{ tx *txdb.Tx }

func (t reservationTable) Insert(r domain.Reservation) error {
	return translate(t.tx.Insert("res/"+r.ID, r))
}

func (t reservationTable) GetForUpdate(id string) (r domain.Reservation, err error) {
	found, err := t.tx.GetForUpdate("res/"+id, &r)
	if err == nil && !found {
		err = domain.ErrNotFound
	}
	return r, translate(err)
}

func (t reservationTable) Save(r domain.Reservation) error {
	return translate(t.tx.Put("res/"+r.ID, r))
}

func (s TxStore) Reservation(id string) (r domain.Reservation, err error) {
	tx := s.DB.Begin()
	defer tx.Rollback()
	if !tx.Get("res/"+id, &r) {
		err = domain.ErrNotFound
	}
	return r, err
}

func (s TxStore) Reservations() ([]domain.Reservation, error) {
	out := []domain.Reservation{}
	for _, k := range s.DB.Scan("res/") {
		r, err := s.Reservation(k[4:])
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}
