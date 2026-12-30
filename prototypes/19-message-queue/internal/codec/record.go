// Package codec serialises records. One record is one message. The same bytes are used on disk and on the TCP wire,
// so the broker never has to re-serialise (the chapter's "avoid extra copying").
//
// Layout (big endian):
//
//	u32 length of everything after this field
//	u32 CRC32 of everything after this field
//	u64 offset
//	u64 timestamp (unix millis)
//	u64 producer id      (0 = not idempotent)
//	u32 sequence number  (per producer, per partition)
//	u32 leader epoch     (which leader wrote it)
//	u16 tag length, u32 key length
//	tag bytes, key bytes, value bytes
package codec

import (
	"encoding/binary"
	"errors"
	"fmt"

	"prototypes/19-message-queue/internal/checksum"
	"prototypes/19-message-queue/internal/domain"
)

// HeaderSize is the number of bytes before the variable-length fields.
const HeaderSize = 4 + 4 + 8 + 8 + 8 + 4 + 4 + 2 + 4

var (
	ErrShort   = errors.New("incomplete record (torn write)")
	ErrCorrupt = errors.New("corrupt record: CRC mismatch")
)

// Append encodes r at the end of dst.
func Append(dst []byte, r domain.Record) []byte {
	start := len(dst)
	be := binary.BigEndian
	dst = be.AppendUint32(dst, 0) // length, patched below
	dst = be.AppendUint32(dst, 0) // crc, patched below
	dst = be.AppendUint64(dst, r.Offset)
	dst = be.AppendUint64(dst, uint64(r.Timestamp))
	dst = be.AppendUint64(dst, r.ProducerID)
	dst = be.AppendUint32(dst, r.Seq)
	dst = be.AppendUint32(dst, r.Epoch)
	dst = be.AppendUint16(dst, uint16(len(r.Tag)))
	dst = be.AppendUint32(dst, uint32(len(r.Key)))
	dst = append(dst, r.Tag...)
	dst = append(dst, r.Key...)
	dst = append(dst, r.Value...)
	be.PutUint32(dst[start:], uint32(len(dst)-start-4))
	be.PutUint32(dst[start+4:], checksum.CRC32(dst[start+8:]))
	return dst
}

// Decode reads one record from the front of b and returns its size.
func Decode(b []byte) (domain.Record, int, error) {
	be := binary.BigEndian
	if len(b) < HeaderSize {
		return domain.Record{}, 0, ErrShort
	}
	size := 4 + int(be.Uint32(b))
	if size < HeaderSize {
		return domain.Record{}, 0, ErrCorrupt
	}
	if size > len(b) {
		return domain.Record{}, 0, ErrShort
	}
	if checksum.CRC32(b[8:size]) != be.Uint32(b[4:]) {
		return domain.Record{}, 0, ErrCorrupt
	}
	tagLen, keyLen := int(be.Uint16(b[40:])), int(be.Uint32(b[42:]))
	if HeaderSize+tagLen+keyLen > size {
		return domain.Record{}, 0, fmt.Errorf("%w: bad field lengths", ErrCorrupt)
	}
	body := b[HeaderSize:size]
	return domain.Record{
		Offset:     be.Uint64(b[8:]),
		Timestamp:  int64(be.Uint64(b[16:])),
		ProducerID: be.Uint64(b[24:]),
		Seq:        be.Uint32(b[32:]),
		Epoch:      be.Uint32(b[36:]),
		Tag:        string(body[:tagLen]),
		Key:        string(body[tagLen : tagLen+keyLen]),
		Value:      append([]byte(nil), body[tagLen+keyLen:]...),
	}, size, nil
}

// Offset and Size peek at a header without decoding (or verifying) the record.
func Offset(hdr []byte) uint64 { return binary.BigEndian.Uint64(hdr[8:]) }

// Size is the total encoded length of the record that starts at hdr.
func Size(hdr []byte) int64 { return 4 + int64(binary.BigEndian.Uint32(hdr)) }
