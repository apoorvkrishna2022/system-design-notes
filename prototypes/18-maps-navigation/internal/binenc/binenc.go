// Package binenc is the compact integer coding used for routing tiles.
//
// A "varint" writes a number 7 bits at a time, lowest first, setting the high
// bit while more bytes follow: small numbers take one byte. Negative numbers
// are "zigzag" mapped first (0,-1,1,-2 -> 0,1,2,3) so they stay small too.
// Storing differences between neighbouring values (delta coding) keeps the
// numbers small in the first place.
package binenc

import "errors"

var ErrTruncated = errors.New("binenc: truncated or overlong data")

func AppendUvarint(b []byte, v uint64) []byte {
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}

func AppendVarint(b []byte, v int64) []byte {
	return AppendUvarint(b, uint64(v<<1)^uint64(v>>63))
}

// Reader decodes a buffer; the first error sticks.
type Reader struct {
	B   []byte
	Err error
}

func (r *Reader) Uvarint() (v uint64) {
	for shift := 0; shift < 64; shift += 7 {
		if len(r.B) == 0 {
			break
		}
		c := r.B[0]
		r.B = r.B[1:]
		v |= uint64(c&0x7f) << shift
		if c < 0x80 {
			return v
		}
	}
	r.Err, r.B = ErrTruncated, nil
	return 0
}

func (r *Reader) Varint() int64 {
	u := r.Uvarint()
	return int64(u>>1) ^ -int64(u&1)
}
