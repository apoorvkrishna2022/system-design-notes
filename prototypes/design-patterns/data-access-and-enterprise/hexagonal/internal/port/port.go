// Package port holds the interfaces on the hexagon's edge. They are written in
// the application's words, not the vendor's.
package port

import "prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/domain"

// Payments is a DRIVING port: the outside world calls the application.
type Payments interface {
	Pay(key string, cents int64) (domain.Payment, error)
}

// Repository and Processor are DRIVEN ports: the application calls out.
type Repository interface {
	Find(key string) (domain.Payment, error)
	Save(p domain.Payment) error
}

type Processor interface {
	// Charge must be idempotent on key, so a retry never charges twice.
	Charge(key string, cents int64) (ref string, err error)
}
