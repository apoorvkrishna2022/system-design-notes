// Package repository defines how the services see storage, and implements it on
// the tiny database (txdb) or in memory.
package repository

import "prototypes/22-hotel-reservation/internal/domain"

// InventoryRepository is the room_type_inventory table inside one transaction.
type InventoryRepository interface {
	Get(hotel, roomType, date string) (domain.Inventory, error)          // plain SELECT
	GetForUpdate(hotel, roomType, date string) (domain.Inventory, error) // locks the row
	Create(domain.Inventory) error
	Save(domain.Inventory) error
}

// ReservationRepository is the reservation table inside one transaction.
type ReservationRepository interface {
	Insert(domain.Reservation) error // fails with domain.ErrDuplicate
	GetForUpdate(id string) (domain.Reservation, error)
	Save(domain.Reservation) error
}

// UnitOfWork is one database transaction spanning both tables, which is why the
// chapter keeps reservation and inventory in one service and one database.
type UnitOfWork interface {
	Inventory() InventoryRepository
	Reservations() ReservationRepository
	Commit() error
	Rollback() // safe after Commit
}

// Store hands out transactions. hotelID is the sharding key.
type Store interface {
	Begin(hotelID string) UnitOfWork
	Reservation(id string) (domain.Reservation, error)
	Reservations() ([]domain.Reservation, error)
}

type HotelRepository interface {
	Hotel(id string) (domain.Hotel, error)
}

// PaymentRepository belongs to the payment service, a separate database.
type PaymentRepository interface {
	Record(reservationID string, amount int) // idempotent
	Remove(reservationID string)
	Exists(reservationID string) bool
}
