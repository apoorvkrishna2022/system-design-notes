// Package service is the broker logic: replication, producing, consumer groups.
package service

import (
	"slices"

	"prototypes/19-message-queue/internal/domain"
	"prototypes/19-message-queue/internal/repository"
)

// A replica is one broker's copy of a partition. Besides the log it keeps two
// things that are DERIVED from the log, so they survive failover for free:
// the high watermark and the idempotent-producer state.

type producerState struct {
	seq    uint32 // last sequence number appended
	offset uint64 // offset it was stored at
}

type replica struct {
	log repository.PartitionLog
	// hw (high watermark): every record below it is on all in-sync replicas.
	// Consumers may only read below hw, so they never see data that a failover
	// could take back.
	hw        uint64
	producers map[uint64]producerState
}

func newReplica(l repository.PartitionLog) (*replica, error) {
	r := &replica{log: l}
	return r, r.rebuildProducers()
}

func (r *replica) rebuildProducers() error {
	r.producers = map[uint64]producerState{}
	for off := r.log.StartOffset(); off < r.log.EndOffset(); {
		recs, err := r.log.Read(off, 1000)
		if err != nil || len(recs) == 0 {
			return err
		}
		r.track(recs)
		off = recs[len(recs)-1].Offset + 1
	}
	return nil
}

func (r *replica) track(recs []domain.Record) {
	for _, rec := range recs {
		if rec.ProducerID != 0 {
			r.producers[rec.ProducerID] = producerState{rec.Seq, rec.Offset}
		}
	}
}

func (r *replica) append(recs []domain.Record) error {
	if err := r.log.Append(recs); err != nil {
		return err
	}
	r.track(recs)
	return nil
}

func (r *replica) epochAt(offset uint64) uint32 {
	recs, err := r.log.Read(offset, 1)
	if err != nil || len(recs) == 0 {
		return 0
	}
	return recs[0].Epoch
}

// reconcile cuts off the part of a follower's log that the current leader does
// not have. Two logs agree up to offset N if the record at N-1 was written by
// the same leader epoch, so walk back until that holds. Example: an old leader
// wrote offsets 5..7 that nobody copied; the new leader wrote its own 5..7 in a
// later epoch. The old leader must throw its version away.
func (r *replica) reconcile(leader *replica) (dropped uint64, err error) {
	before := r.log.EndOffset()
	end := min(before, leader.log.EndOffset())
	for end > r.log.StartOffset() && r.epochAt(end-1) != leader.epochAt(end-1) {
		end--
	}
	if end == before {
		return 0, nil
	}
	if err := r.log.TruncateTo(end); err != nil {
		return 0, err
	}
	r.hw = min(r.hw, end)
	return before - end, r.rebuildProducers()
}

func remove(xs []int, x int) []int {
	return slices.DeleteFunc(slices.Clone(xs), func(v int) bool { return v == x })
}
