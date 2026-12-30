package repository

// A command is stored as a fixed 72-byte record, so record N is at offset
// N*72 and writing needs no allocation or parsing:
//
//	crc4 | seq8 | time8 | type1 side1 pad2 | qty8 | price8 | order8 | symbol8 | user16
//
// The CRC-32 covers the rest. A half-written record fails it.

import (
	"bytes"
	"encoding/binary"

	"prototypes/28-stock-exchange/internal/domain"
)

const recordSize = 72

var crcTable = func() (t [256]uint32) {
	for i := range t {
		c := uint32(i)
		for range 8 {
			c = c>>1 ^ 0xEDB88320*(c&1) // CRC-32 polynomial, bit reflected
		}
		t[i] = c
	}
	return
}()

func crc32(b []byte) uint32 {
	c := ^uint32(0)
	for _, x := range b {
		c = crcTable[byte(c)^x] ^ c>>8
	}
	return ^c
}

func encode(r []byte, c domain.Command) {
	le := binary.LittleEndian
	clear(r[:recordSize])
	le.PutUint64(r[4:], c.Seq)
	le.PutUint64(r[12:], uint64(c.Time))
	r[20], r[21] = byte(c.Type), byte(c.Side)
	le.PutUint64(r[24:], uint64(c.Qty))
	le.PutUint64(r[32:], uint64(c.Price))
	le.PutUint64(r[40:], c.OrderID)
	copy(r[48:56], c.Symbol)
	copy(r[56:72], c.User)
	le.PutUint32(r, crc32(r[4:recordSize]))
}

func decode(r []byte) (domain.Command, bool) {
	le := binary.LittleEndian
	if le.Uint32(r) != crc32(r[4:recordSize]) {
		return domain.Command{}, false
	}
	return domain.Command{
		Seq: le.Uint64(r[4:]), Time: int64(le.Uint64(r[12:])),
		Type: domain.CommandType(r[20]), Side: domain.Side(r[21]),
		Qty: int64(le.Uint64(r[24:])), Price: int64(le.Uint64(r[32:])), OrderID: le.Uint64(r[40:]),
		Symbol: string(bytes.TrimRight(r[48:56], "\x00")), User: string(bytes.TrimRight(r[56:72], "\x00")),
	}, true
}
