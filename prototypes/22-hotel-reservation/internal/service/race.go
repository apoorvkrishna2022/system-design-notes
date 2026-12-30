package service

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/repository"
)

// Load generator behind the concurrency comparison.

type RaceResult struct {
	Booked, SoldOut, Failed int
	Reserved, Limit         int // worst row
	Retries                 int
	Elapsed                 time.Duration
}

// Race sends `users` simultaneous one-room, 3-night bookings at `roomTypes`
// room types (1 = everybody fights over the same rows).
func Race(store repository.Store, strategy Strategy, users, roomTypes, rooms, overPct int) (RaceResult, error) {
	svc := NewReservations(store, nil, strategy)
	nights := []string{"2027-03-01", "2027-03-02", "2027-03-03"}
	types := make([]string, roomTypes)
	for i := range types {
		types[i] = fmt.Sprintf("type%d", i)
		if err := svc.Prepopulate("h1", types[i], rooms, overPct, nights); err != nil {
			return RaceResult{}, err
		}
	}
	res := RaceResult{Limit: rooms * (100 + overPct) / 100}
	var mu sync.Mutex
	var wg sync.WaitGroup
	start := make(chan struct{})
	for u := range users {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			retries := 0
			err := withRetry(store, "h1", &retries, func(w repository.UnitOfWork) error {
				return strategy.Reserve(w.Inventory(), Stay{"h1", types[u%roomTypes], nights, 1}, 200*time.Microsecond)
			})
			mu.Lock()
			defer mu.Unlock()
			res.Retries += retries
			switch {
			case err == nil:
				res.Booked++
			case errors.Is(err, domain.ErrNoRooms), errors.Is(err, domain.ErrCheck):
				res.SoldOut++
			default:
				res.Failed++
			}
		}()
	}
	began := time.Now()
	close(start)
	wg.Wait()
	res.Elapsed = time.Since(began)
	w := store.Begin("h1")
	defer w.Rollback()
	for _, t := range types {
		row, err := w.Inventory().Get("h1", t, nights[0])
		if err != nil {
			return res, err
		}
		res.Reserved = max(res.Reserved, row.Reserved)
	}
	return res, nil
}
