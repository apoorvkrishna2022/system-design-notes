// Package domain holds the vocabulary of the broker. It imports no other layer.
package domain

import "errors"

// Record is one stored message.
type Record struct {
	Offset     uint64
	Timestamp  int64  // unix millis
	ProducerID uint64 // 0 = not idempotent
	Seq        uint32 // per producer, per partition
	Epoch      uint32 // which leader wrote it
	Tag        string
	Key        string
	Value      []byte
}

// Msg is what an application hands to the producer.
type Msg struct {
	Key, Tag string
	Value    []byte
}

// Acks is how many copies must exist before a write is acknowledged.
type Acks int

const (
	AcksNone   Acks = 0  // fire and forget
	AcksLeader Acks = 1  // the leader has written it
	AcksAll    Acks = -1 // every in-sync replica has it
)

// PartitionInfo is a snapshot of one partition's metadata.
type PartitionInfo struct {
	Topic         string
	Partition     int
	Leader        int // -1 = offline
	Epoch         uint32
	Replicas, ISR []int
	HighWatermark uint64
	LogEnd        map[int]uint64
	Segments      int
}

// Ledger is the output of a consumer: how often each payment was applied, and
// (for exactly-once) the next offset to read.
type Ledger struct {
	Applied map[string]int
	Offset  uint64
}

var (
	ErrNotLeader    = errors.New("not the leader for this partition")
	ErrOffline      = errors.New("partition offline: no eligible leader")
	ErrNotEnough    = errors.New("not enough in-sync replicas")
	ErrAckTimeout   = errors.New("timed out waiting for replicas")
	ErrNoResponse   = errors.New("response lost on the network")
	ErrSequence     = errors.New("out of order sequence number")
	ErrRebalancing  = errors.New("group is rebalancing: rejoin")
	ErrStaleMember  = errors.New("unknown member or old generation")
	ErrUnknownTopic = errors.New("unknown topic or partition")
)
