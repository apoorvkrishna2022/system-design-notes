package service

import (
	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/repository"
)

// Availability is the read-heavy path: cache first, database on a miss. It may
// be slightly stale; booking always checks the database.
type Availability struct {
	cache  repository.Cache
	source *Reservations
}

func NewAvailability(cache repository.Cache, source *Reservations) *Availability {
	return &Availability{cache, source}
}

type CachedDay struct {
	Date      string `json:"date"`
	Available int    `json:"available"`
	From      string `json:"from"`
}

func (a *Availability) Lookup(hotel, roomType, start, end string) ([]CachedDay, error) {
	nights, err := domain.Nights(start, end)
	if err != nil {
		return nil, err
	}
	var out []CachedDay
	for _, d := range nights {
		key := domain.InventoryKey(hotel, roomType, d)
		if v, ok := a.cache.Get(key); ok {
			out = append(out, CachedDay{d, v, "cache"})
			continue
		}
		info, err := a.source.Quote(hotel, roomType, []string{d})
		if err != nil {
			return nil, err
		}
		// Filling on a miss can race with the CDC syncer and put a slightly
		// older value back; the TTL bounds how long that can last.
		a.cache.Put(key, info[0].Available)
		out = append(out, CachedDay{d, info[0].Available, "database"})
	}
	return out, nil
}
