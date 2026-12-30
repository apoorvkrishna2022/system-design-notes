package lsm

import (
	"encoding/binary"
	"errors"
	"io"

	"prototypes/06-kv-store/internal/crc32"
)

// record is one key with its value, or with a tombstone. A delete cannot just
// remove data, because older immutable files still hold the value; it writes a
// marker that hides them until compaction throws both away.
type record struct {
	key     string
	value   []byte
	deleted bool
}

// The on-disk frame, used by both the commit log and SSTables:
//
//	crc32(4) | bodyLen(4) | flags(1) | keyLen(4) | key | value
const headerSize = 8

var errCorrupt = errors.New("lsm: corrupt or torn record")

func appendRecord(dst []byte, r record) []byte {
	body := []byte{0}
	if r.deleted {
		body[0] = 1
	}
	body = binary.LittleEndian.AppendUint32(body, uint32(len(r.key)))
	body = append(body, r.key...)
	body = append(body, r.value...)
	dst = binary.LittleEndian.AppendUint32(dst, crc32.Checksum(body))
	dst = binary.LittleEndian.AppendUint32(dst, uint32(len(body)))
	return append(dst, body...)
}

// readRecord reads one frame and reports how many bytes it used. io.EOF means a
// clean end; errCorrupt means a partial or damaged frame.
func readRecord(r io.Reader) (record, int, error) {
	var head [headerSize]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			err = errCorrupt
		}
		return record{}, 0, err
	}
	n := binary.LittleEndian.Uint32(head[4:])
	if n < 5 || n > 64<<20 {
		return record{}, 0, errCorrupt
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return record{}, 0, errCorrupt
	}
	if crc32.Checksum(body) != binary.LittleEndian.Uint32(head[:4]) {
		return record{}, 0, errCorrupt
	}
	klen := binary.LittleEndian.Uint32(body[1:5])
	if klen > n-5 {
		return record{}, 0, errCorrupt
	}
	return record{key: string(body[5 : 5+klen]), value: body[5+klen:], deleted: body[0] == 1},
		headerSize + int(n), nil
}
