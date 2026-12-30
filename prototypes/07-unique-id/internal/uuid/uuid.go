// Package uuid hand-builds version 4 and version 7 UUIDs.
package uuid

import (
	"crypto/rand"
	"encoding/binary"
	"sync"

	"prototypes/07-unique-id/internal/clock"
)

// UUID is 128 bits: too big for the chapter's 64-bit requirement, but it needs
// no machine IDs and no coordination at all.
type UUID [16]byte

// NewV4 is 122 random bits plus 6 fixed bits of version and variant
// (RFC 9562). Uniqueness is statistical, and values arrive in random order.
func NewV4() UUID {
	var u UUID
	rand.Read(u[:]) // crypto/rand never fails on supported platforms
	u.stamp(4)
	return u
}

func (u *UUID) stamp(version byte) {
	u[6] = u[6]&0x0f | version<<4 // high nibble of byte 6: version
	u[8] = u[8]&0x3f | 0x80       // top two bits of byte 8: variant "10"
}

// V7 generates version 7 UUIDs: a 48-bit Unix millisecond timestamp first, so
// they sort by time, then random bits. To stay ordered inside one millisecond
// the 12 bits after the version are used as a counter.
type V7 struct {
	mu      sync.Mutex
	clock   clock.Clock
	lastMs  int64
	counter uint16
}

// NewV7 creates a generator reading the given clock.
func NewV7(c clock.Clock) *V7 { return &V7{clock: c} }

// Next returns a UUIDv7 greater than every earlier one from this value.
func (g *V7) Next() UUID {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.clock.NowMillis()
	if now > g.lastMs {
		g.lastMs, g.counter = now, 0
	} else if g.counter++; g.counter > 0x0fff {
		g.lastMs, g.counter = g.lastMs+1, 0 // borrow from the future
	}
	var u UUID
	rand.Read(u[8:])
	binary.BigEndian.PutUint64(u[:8], uint64(g.lastMs)<<16|uint64(g.counter))
	u.stamp(7)
	return u
}

// String formats the usual 8-4-4-4-12 hex form.
func (u UUID) String() string {
	const hexDigits = "0123456789abcdef"
	out := make([]byte, 0, 36)
	for i, b := range u {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			out = append(out, '-')
		}
		out = append(out, hexDigits[b>>4], hexDigits[b&0x0f])
	}
	return string(out)
}
