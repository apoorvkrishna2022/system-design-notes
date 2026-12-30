package repository

import (
	"errors"
	"fmt"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/hashfn"
)

// ShardedStore is a second Store implementation: one database per shard, chosen
// by hash(hotel_id). Every booking names its hotel, so it touches one shard. A
// lookup by reservation ID alone does not, and has to ask them all.

type ShardedStore struct{ Shards []Store }

func ShardOf(hotel string, n int) int { return int(hashfn.FNV1a([]byte(hotel)) % uint64(n)) }

func (s ShardedStore) Begin(hotelID string) UnitOfWork {
	return s.Shards[ShardOf(hotelID, len(s.Shards))].Begin(hotelID)
}

func (s ShardedStore) Reservation(id string) (domain.Reservation, error) {
	for _, shard := range s.Shards { // scatter-gather
		r, err := shard.Reservation(id)
		if !errors.Is(err, domain.ErrNotFound) {
			return r, err
		}
	}
	return domain.Reservation{}, domain.ErrNotFound
}

func (s ShardedStore) Reservations() ([]domain.Reservation, error) {
	out := []domain.Reservation{}
	for _, shard := range s.Shards {
		part, err := shard.Reservations()
		if err != nil {
			return nil, err
		}
		out = append(out, part...)
	}
	return out, nil
}

// ShardReport shows how evenly hotels spread and what `hash % n` costs when n
// changes (consistent hashing, chapter 5, exists to shrink that number).
func ShardReport(hotels, shards int) (lo, hi, moved int) {
	count := make([]int, shards)
	for i := range hotels {
		id := fmt.Sprintf("hotel-%d", i)
		count[ShardOf(id, shards)]++
		if ShardOf(id, shards) != ShardOf(id, shards+1) {
			moved++
		}
	}
	lo, hi = count[0], count[0]
	for _, c := range count {
		lo, hi = min(lo, c), max(hi, c)
	}
	return lo, hi, moved
}
