// Package commitlog is an append-only file of checksummed records. A record is
// either completely there or, after a crash in the middle of the write, not
// there at all. That all-or-nothing property is what makes an atomic commit
// out of several pieces of data: put them in one record.
//
//	u32 length | u32 CRC32 | payload
package commitlog

import (
	"encoding/binary"
	"os"

	"prototypes/21-ad-click-aggregation/internal/checksum"
)

type Log struct {
	f    *os.File
	size int64
}

// Open replays every intact record and truncates a damaged tail.
func Open(path string, replay func([]byte) error) (*Log, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		f.Close()
		return nil, err
	}
	good := 0
	for len(data)-good >= 8 {
		n := int(binary.BigEndian.Uint32(data[good:]))
		if n > len(data)-good-8 {
			break
		}
		p := data[good+8 : good+8+n]
		if checksum.CRC32(p) != binary.BigEndian.Uint32(data[good+4:]) {
			break
		}
		if err := replay(p); err != nil {
			f.Close()
			return nil, err
		}
		good += 8 + n
	}
	if err := f.Truncate(int64(good)); err != nil {
		f.Close()
		return nil, err
	}
	return &Log{f, int64(good)}, nil
}

func encode(p []byte) []byte {
	b := binary.BigEndian.AppendUint32(nil, uint32(len(p)))
	b = binary.BigEndian.AppendUint32(b, checksum.CRC32(p))
	return append(b, p...)
}

// Append writes one record. (A production system would also fsync.)
func (l *Log) Append(p []byte) error {
	n, err := l.f.WriteAt(encode(p), l.size)
	l.size += int64(n)
	return err
}

// AppendTorn simulates a crash halfway through Append.
func (l *Log) AppendTorn(p []byte) error {
	b := encode(p)
	_, err := l.f.WriteAt(b[:len(b)/2], l.size)
	return err
}

func (l *Log) Close() error { return l.f.Close() }
