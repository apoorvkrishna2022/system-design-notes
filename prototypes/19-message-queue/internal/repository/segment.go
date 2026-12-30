package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"prototypes/19-message-queue/internal/codec"
	"prototypes/19-message-queue/internal/domain"
)

// A segment is one file holding a contiguous run of offsets. Only the newest
// segment of a partition is written to; older ones are immutable, so retention
// is just "delete the oldest file" instead of rewriting a huge one.

const indexEvery = 512 // bytes between two sparse index entries

type indexEntry struct {
	offset uint64
	pos    int64
}

type segment struct {
	base      uint64 // first offset in this file
	next      uint64 // offset after the last record
	f         *os.File
	size      int64
	index     []indexEntry // sparse: offset -> file position
	lastIndex int64
}

func segmentName(dir string, base uint64) string {
	return filepath.Join(dir, fmt.Sprintf("%020d.log", base))
}

// openSegment opens (or creates) a segment and recovers it: scan from the
// start, stop at the first record that is incomplete or fails its CRC, and cut
// the file there. That is how a log survives a crash in the middle of a write.
func openSegment(dir string, base uint64) (*segment, int64, error) {
	f, err := os.OpenFile(segmentName(dir, base), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, 0, err
	}
	data, err := os.ReadFile(f.Name())
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	s := &segment{base: base, next: base, f: f}
	for int(s.size) < len(data) {
		r, n, err := codec.Decode(data[s.size:])
		if err != nil {
			break
		}
		s.note(r.Offset, n)
	}
	cut := int64(len(data)) - s.size
	if cut > 0 {
		if err := f.Truncate(s.size); err != nil {
			f.Close()
			return nil, 0, err
		}
	}
	return s, cut, nil
}

// note records that a record of n bytes now sits at the end of the segment.
func (s *segment) note(offset uint64, n int) {
	if len(s.index) == 0 || s.size-s.lastIndex >= indexEvery {
		s.index = append(s.index, indexEntry{offset, s.size})
		s.lastIndex = s.size
	}
	s.size += int64(n)
	s.next = offset + 1
}

// position finds where offset starts: binary search the sparse index for the
// closest entry at or before it, then walk forward record by record. A sparse
// index is tiny enough to keep in memory even for huge logs.
func (s *segment) position(offset uint64) (int64, error) {
	i := sort.Search(len(s.index), func(i int) bool { return s.index[i].offset > offset }) - 1
	if i < 0 {
		return 0, nil
	}
	pos := s.index[i].pos
	var hdr [codec.HeaderSize]byte
	for pos < s.size {
		if _, err := s.f.ReadAt(hdr[:], pos); err != nil {
			return 0, err
		}
		if codec.Offset(hdr[:]) >= offset {
			break
		}
		pos += codec.Size(hdr[:])
	}
	return pos, nil
}

func (s *segment) readFrom(offset uint64, max int) ([]domain.Record, error) {
	pos, err := s.position(offset)
	if err != nil {
		return nil, err
	}
	// One large sequential read, then decode in memory.
	want := min(s.size-pos, 64<<10)
	var out []domain.Record
	for pos < s.size && len(out) < max {
		buf := make([]byte, want)
		if _, err := s.f.ReadAt(buf, pos); err != nil {
			return nil, err
		}
		used := 0
		for len(out) < max {
			r, n, err := codec.Decode(buf[used:])
			if err == codec.ErrShort {
				break
			}
			if err != nil {
				return nil, err
			}
			out = append(out, r)
			used += n
		}
		if used == 0 { // one record bigger than the buffer
			want = min(s.size-pos, want*2)
			continue
		}
		pos += int64(used)
		want = min(s.size-pos, 64<<10)
	}
	return out, nil
}
