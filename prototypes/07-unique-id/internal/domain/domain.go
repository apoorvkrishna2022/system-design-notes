// Package domain holds the ID format and the errors. It imports no other layer.
package domain

import (
	"errors"
	"time"
)

// A Snowflake ID is one 64-bit integer:
//
//	 1 bit   41 bits                 5 bits   5 bits    12 bits
//	+---+--------------------------+--------+---------+----------+
//	| 0 | milliseconds since epoch |   dc   | machine | sequence |
//	+---+--------------------------+--------+---------+----------+
//
// Time is in the highest bits, so sorting IDs as numbers sorts them by time.
// (dc, machine) make two servers unable to produce the same number, and the
// sequence separates IDs made by one server inside one millisecond. No server
// ever has to talk to another to mint an ID.
const (
	TimeBits, DCBits, MachineBits, SeqBits = 41, 5, 5, 12

	MaxTime    = 1<<TimeBits - 1
	MaxDC      = 1<<DCBits - 1
	MaxMachine = 1<<MachineBits - 1
	MaxSeq     = 1<<SeqBits - 1

	MachineShift = SeqBits
	DCShift      = SeqBits + MachineBits
	TimeShift    = SeqBits + MachineBits + DCBits

	// EpochMillis is 2024-01-01T00:00:00Z. A custom, recent epoch gives the
	// full 2^41 ms (about 69.7 years) of life from that date.
	EpochMillis int64 = 1704067200000
)

// Compose packs the four fields into one integer.
func Compose(unixMillis, dc, machine, seq int64) int64 {
	return (unixMillis-EpochMillis)<<TimeShift | dc<<DCShift | machine<<MachineShift | seq
}

// Parts is a decoded Snowflake ID.
type Parts struct {
	Time     time.Time `json:"time"`
	DC       int64     `json:"datacenter"`
	Machine  int64     `json:"machine"`
	Sequence int64     `json:"sequence"`
}

// Decode splits an ID back into its fields: just shifts and masks.
func Decode(id int64) Parts {
	return Parts{
		Time:     time.UnixMilli(id>>TimeShift + EpochMillis).UTC(),
		DC:       id >> DCShift & MaxDC,
		Machine:  id >> MachineShift & MaxMachine,
		Sequence: id & MaxSeq,
	}
}

// ErrClockBackwards is returned when it is not safe to mint an ID.
var ErrClockBackwards = errors.New("clock moved backwards")

// ErrServerDown means the ticket server cannot be reached.
var ErrServerDown = errors.New("ticket server is down")

// Lease is a worker ID held by one server until it expires.
type Lease struct {
	Owner   string
	Expires int64 // Unix milliseconds
}
