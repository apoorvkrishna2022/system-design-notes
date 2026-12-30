// Package repository is the storage behind the generators. In production these
// would be a local file, a small database, or ZooKeeper/etcd.
package repository

import "prototypes/07-unique-id/internal/domain"

// HighWaterRepository keeps one number that must never go backwards: the last
// ticket or timestamp that may already have been handed out.
type HighWaterRepository interface {
	Load() (int64, error) // 0 if nothing was ever saved
	Save(mark int64) error
}

// LeaseRepository keeps which server holds which worker ID.
type LeaseRepository interface {
	Get(id int) (domain.Lease, bool)
	Put(id int, lease domain.Lease)
}
