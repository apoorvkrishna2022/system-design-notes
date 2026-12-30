package service

import (
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"prototypes/19-message-queue/internal/domain"
	"prototypes/19-message-queue/internal/partitioner"
)

var nextProducerID atomic.Uint64

// Producer is the client library. As in the chapter, routing lives INSIDE the
// producer: it picks the partition, caches who leads it, and sends straight to
// that broker.
type Producer struct {
	c          *Cluster
	Acks       domain.Acks
	Idempotent bool
	Retries    int
	Backoff    time.Duration // doubles after every failed attempt

	id      uint64
	seq     map[string]uint32 // next sequence number per topic-partition
	leaders map[string]int    // cached routing table
}

// NewProducer returns an idempotent acks=all producer. A Producer is meant to
// be used by one goroutine.
func NewProducer(c *Cluster) *Producer {
	return &Producer{c: c, Acks: domain.AcksAll, Idempotent: true, Retries: 3, Backoff: time.Millisecond,
		id: nextProducerID.Add(1), seq: map[string]uint32{}, leaders: map[string]int{}}
}

// Send routes by key and returns where the message landed.
func (p *Producer) Send(topic, key, value string) (partition int, offset uint64, err error) {
	n := p.c.Partitions(topic)
	if n == 0 {
		return 0, 0, fmt.Errorf("%w: %s", domain.ErrUnknownTopic, topic)
	}
	partition = partitioner.For(key, n)
	offset, err = p.SendBatch(topic, partition, []domain.Msg{{Key: key, Value: []byte(value)}})
	return partition, offset, err
}

// SendBatch sends messages to one partition as a single request and returns
// the offset of the last one.
func (p *Producer) SendBatch(topic string, partition int, msgs []domain.Msg) (uint64, error) {
	tp := topic + "-" + strconv.Itoa(partition)
	recs := make([]domain.Record, len(msgs))
	for i, m := range msgs {
		recs[i] = domain.Record{Key: m.Key, Tag: m.Tag, Value: m.Value}
		if p.Idempotent {
			// The numbers are fixed BEFORE the first attempt, so a retry
			// carries exactly the same ones and the broker can spot it.
			recs[i].ProducerID, recs[i].Seq = p.id, p.seq[tp]+uint32(i)
		}
	}
	backoff := p.Backoff
	var err error
	for attempt := 0; ; attempt++ {
		var off uint64
		leader, cached := p.leaders[tp]
		if !cached {
			leader, err = p.c.Leader(topic, partition)
			if err == nil {
				p.leaders[tp] = leader
			}
		}
		if cached || err == nil {
			off, err = p.c.Produce(leader, topic, partition, recs, p.Acks)
			if err == nil {
				p.seq[tp] += uint32(len(recs))
				return off, nil
			}
		}
		if p.Acks == domain.AcksNone || attempt >= p.Retries {
			// The batch may or may not be in the log. Reusing its sequence
			// numbers for different messages would make the broker drop them as
			// duplicates, so start over under a new producer id.
			p.id, p.seq = nextProducerID.Add(1), map[string]uint32{}
			return 0, err
		}
		delete(p.leaders, tp) // stale routing table: ask again
		time.Sleep(backoff)
		backoff *= 2
	}
}
