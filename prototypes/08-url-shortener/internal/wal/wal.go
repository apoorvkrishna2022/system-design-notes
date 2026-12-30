package wal

// Write-ahead log: the durability mechanism under each database shard.
//
// Every write is appended to a file before it is acknowledged; on restart the
// file is replayed to rebuild memory. A crash can leave half a record at the
// end, so each record carries its length and a CRC:
//
//	[4 bytes length][4 bytes CRC32 of payload][payload]
//
// Replay stops at the first record that is short or fails its checksum and
// truncates the file there, so later appends are not hidden behind garbage.

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
	"prototypes/08-url-shortener/internal/hashfn"
)

type WAL struct {
	f *os.File
	// Sync forces every record to disk (fsync). Without it a record survives
	// a process crash but not a power cut. Off by default to keep demos fast.
	Sync bool
}

// Open replays existing records into apply, then opens for appending.
func Open(path string, apply func([]byte)) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	r := bufio.NewReader(f)
	var good int64
	var header [8]byte
	for {
		if _, err := io.ReadFull(r, header[:]); err != nil {
			break
		}
		n := binary.LittleEndian.Uint32(header[:4])
		if int64(n) > info.Size()-good-8 { // corrupt length
			break
		}
		payload := make([]byte, n)
		if _, err := io.ReadFull(r, payload); err != nil {
			break
		}
		if hashfn.CRC32(payload) != binary.LittleEndian.Uint32(header[4:]) {
			break
		}
		apply(payload)
		good += 8 + int64(n)
	}
	if err := f.Truncate(good); err != nil {
		return nil, err
	}
	if _, err := f.Seek(good, io.SeekStart); err != nil {
		return nil, err
	}
	return &WAL{f: f}, nil
}

func (w *WAL) Append(payload []byte) error {
	rec := make([]byte, 8+len(payload))
	binary.LittleEndian.PutUint32(rec, uint32(len(payload)))
	binary.LittleEndian.PutUint32(rec[4:], hashfn.CRC32(payload))
	copy(rec[8:], payload)
	if _, err := w.f.Write(rec); err != nil {
		return err
	}
	if w.Sync {
		return w.f.Sync()
	}
	return nil
}

// WriteRaw appends bytes without framing, to simulate a torn write.
func (w *WAL) WriteRaw(b []byte) error {
	_, err := w.f.Write(b)
	return err
}

func (w *WAL) Close() error { return w.f.Close() }
