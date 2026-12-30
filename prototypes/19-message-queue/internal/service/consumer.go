package service

import (
	"errors"

	"prototypes/19-message-queue/internal/repository"
)

// Delivery semantics depend on the ORDER of two steps in the consumer: saving
// the result and saving the offset. A crash between them is what differs.
//
//	at-most-once : commit offset, then process  -> crash loses the message
//	at-least-once: process, then commit offset  -> crash repeats the message
//	exactly-once : save result AND offset in one atomic write
type Semantics int

const (
	AtMostOnce Semantics = iota
	AtLeastOnce
	ExactlyOnce
)

// ErrCrash is the simulated death of a consumer.
var ErrCrash = errors.New("consumer crashed")

// ConsumeOne handles the next message of a partition. committed is the group's
// offset on the broker. crash simulates dying between the two steps.
func ConsumeOne(c *Cluster, topic string, partition int, mode Semantics, repo repository.LedgerRepository,
	committed *uint64, crash bool) error {
	ledger, err := repo.Load()
	if err != nil {
		return err
	}
	from := *committed
	if mode == ExactlyOnce {
		from = ledger.Offset // the sink, not the broker, is the source of truth
	}
	recs, _, err := c.Fetch(topic, partition, from, 1, "")
	if err != nil || len(recs) == 0 {
		return err
	}
	r := recs[0]
	switch mode {
	case AtMostOnce:
		*committed = r.Offset + 1
		if crash {
			return ErrCrash
		}
		ledger.Applied[string(r.Value)]++
		return repo.Save(ledger)
	case AtLeastOnce:
		ledger.Applied[string(r.Value)]++
		if err := repo.Save(ledger); err != nil {
			return err
		}
		if crash {
			return ErrCrash
		}
		*committed = r.Offset + 1
	case ExactlyOnce:
		ledger.Applied[string(r.Value)]++
		ledger.Offset = r.Offset + 1
		if err := repo.Save(ledger); err != nil { // one atomic step
			return err
		}
		if crash {
			return ErrCrash
		}
		*committed = ledger.Offset // only informational
	}
	return nil
}
