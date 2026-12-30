// Package repository stores time series, notifications and scrape targets.
// Services see only these interfaces.
package repository

import "prototypes/20-metrics-monitoring/internal/domain"

// SeriesRepository is the time-series database. Three implementations show
// the design space: NaiveStore (rows in a slice), CompressedStore (inverted
// index + Gorilla chunks + downsampling) and DurableStore (the compressed one
// behind a write-ahead log).
type SeriesRepository interface {
	Append(l domain.Labels, s domain.Sample) error
	// Select returns the points in (from, to] of every matching series.
	Select(ms []domain.Matcher, from, to int64) ([]domain.SeriesData, error)
	// Compact downsamples old data and drops expired data.
	Compact(now int64) error
	Stats() domain.Stats
}

// OutboxRepository is the alert store: notifications owed and delivered.
type OutboxRepository interface {
	Load() ([]domain.Notification, error)
	Save([]domain.Notification) error
}

// TargetRepository is service discovery (etcd or ZooKeeper in production).
type TargetRepository interface {
	Register(domain.Target)
	List() []domain.Target
}
