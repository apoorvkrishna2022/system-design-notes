// Package repository holds one interface per aggregate plus its implementations.
// The service layer sees only the interfaces.
//
// journal.go is a write-ahead log: each record is [length][CRC32][payload] and is
// fsynced before being acknowledged. After a crash a half-written last record
// fails the length or checksum test and is truncated. Stands for a redo log.
package repository

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
)

// crcTable holds the CRC-32 (IEEE, reflected polynomial 0xEDB88320) of every
// byte value, so the checksum advances one byte per table lookup.
var crcTable = func() (t [256]uint32) {
	for i := range t {
		c := uint32(i)
		for range 8 {
			if c&1 != 0 {
				c = c>>1 ^ 0xEDB88320
			} else {
				c >>= 1
			}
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

// Journal is an append-only file of checksummed records.
type Journal struct{ f *os.File }

// OpenJournal opens path, passes every intact record to replay, and cuts off a
// torn tail.
func OpenJournal(path string, replay func([]byte) error) (*Journal, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	var good int64
	var head [8]byte
	for {
		if _, err := io.ReadFull(f, head[:]); err != nil {
			break
		}
		n := binary.LittleEndian.Uint32(head[:4])
		if n > 1<<20 {
			break
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(f, body); err != nil {
			break
		}
		if crc32(body) != binary.LittleEndian.Uint32(head[4:]) {
			break
		}
		if err := replay(body); err != nil {
			return nil, errors.Join(err, f.Close())
		}
		good += 8 + int64(n)
	}
	if err := f.Truncate(good); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	if _, err := f.Seek(good, io.SeekStart); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return &Journal{f}, nil
}

// Append writes one record and waits until it is on disk.
func (j *Journal) Append(body []byte) error {
	rec := make([]byte, 8, 8+len(body))
	binary.LittleEndian.PutUint32(rec[:4], uint32(len(body)))
	binary.LittleEndian.PutUint32(rec[4:], crc32(body))
	if _, err := j.f.Write(append(rec, body...)); err != nil {
		return err
	}
	return j.f.Sync()
}

// Close closes the file.
func (j *Journal) Close() error { return j.f.Close() }
