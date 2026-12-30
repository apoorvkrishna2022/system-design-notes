package repository

import (
	"os"
	"slices"
	"strconv"
	"strings"

	"prototypes/19-message-queue/internal/codec"
	"prototypes/19-message-queue/internal/domain"
)

// FileLog is the write-ahead log of ONE replica of ONE partition: a list of
// segment files. Appends are sequential and records are never modified.
type FileLog struct {
	dir          string
	segmentBytes int64
	segments     []*segment // sorted by base offset; last one is active
	sync         bool       // fsync after every append (see README)
	recovered    int64      // bytes of torn tail removed at open
}

// OpenFileLog opens or creates the log in dir, recovering torn writes.
func OpenFileLog(dir string, segmentBytes int64, syncEveryWrite bool) (*FileLog, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var bases []uint64
	for _, e := range entries {
		if b, err := strconv.ParseUint(strings.TrimSuffix(e.Name(), ".log"), 10, 64); err == nil {
			bases = append(bases, b)
		}
	}
	slices.Sort(bases)
	if len(bases) == 0 {
		bases = []uint64{0}
	}
	l := &FileLog{dir: dir, segmentBytes: segmentBytes, sync: syncEveryWrite}
	for _, b := range bases {
		s, cut, err := openSegment(dir, b)
		if err != nil {
			return nil, err
		}
		l.recovered += cut
		l.segments = append(l.segments, s)
	}
	return l, nil
}

func (l *FileLog) active() *segment    { return l.segments[len(l.segments)-1] }
func (l *FileLog) StartOffset() uint64 { return l.segments[0].base }

// EndOffset (LEO, "log end offset") is the offset the next record will get.
func (l *FileLog) EndOffset() uint64 { return l.active().next }

// Append writes records that already carry their offsets, as ONE write call.
// Batching pays off here: 1000 records cost one syscall, not 1000.
func (l *FileLog) Append(recs []domain.Record) error {
	if len(recs) == 0 {
		return nil
	}
	s := l.active()
	if s.size >= l.segmentBytes {
		ns, _, err := openSegment(l.dir, s.next)
		if err != nil {
			return err
		}
		l.segments = append(l.segments, ns)
		s = ns
	}
	var buf []byte
	sizes := make([]int, len(recs))
	for i, r := range recs {
		before := len(buf)
		buf = codec.Append(buf, r)
		sizes[i] = len(buf) - before
	}
	if _, err := s.f.WriteAt(buf, s.size); err != nil {
		return err
	}
	if l.sync {
		if err := s.f.Sync(); err != nil {
			return err
		}
	}
	for i, r := range recs {
		s.note(r.Offset, sizes[i])
	}
	return nil
}

// segmentFor returns the index of the segment that contains offset.
func (l *FileLog) segmentFor(offset uint64) int {
	i, found := slices.BinarySearchFunc(l.segments, offset, func(s *segment, o uint64) int {
		switch {
		case s.base < o:
			return -1
		case s.base > o:
			return 1
		}
		return 0
	})
	if !found {
		i--
	}
	return max(i, 0)
}

// Read returns up to max records starting at offset. Reading does not delete:
// any number of consumer groups can re-read the same data.
func (l *FileLog) Read(offset uint64, max int) ([]domain.Record, error) {
	offset = maxOf(offset, l.StartOffset())
	var out []domain.Record
	for i := l.segmentFor(offset); i < len(l.segments) && len(out) < max; i++ {
		recs, err := l.segments[i].readFrom(offset, max-len(out))
		if err != nil {
			return nil, err
		}
		out = append(out, recs...)
	}
	return out, nil
}

// TruncateTo removes every record at or after offset. Only a follower whose
// log diverged from a new leader ever does this.
func (l *FileLog) TruncateTo(offset uint64) error {
	for len(l.segments) > 1 && l.active().base >= offset {
		s := l.active()
		s.f.Close()
		if err := os.Remove(s.f.Name()); err != nil {
			return err
		}
		l.segments = l.segments[:len(l.segments)-1]
	}
	s := l.active()
	if offset >= s.next {
		return nil
	}
	pos, err := s.position(offset)
	if err != nil {
		return err
	}
	if err := s.f.Truncate(pos); err != nil {
		return err
	}
	s.size, s.next = pos, max(offset, s.base)
	for len(s.index) > 0 && s.index[len(s.index)-1].pos >= pos {
		s.index = s.index[:len(s.index)-1]
	}
	s.lastIndex = 0
	if n := len(s.index); n > 0 {
		s.lastIndex = s.index[n-1].pos
	}
	return nil
}

// ApplyRetention deletes whole old segments while the log is over maxBytes.
// The active segment is never deleted.
func (l *FileLog) ApplyRetention(maxBytes int64) (removed int) {
	var total int64
	for _, s := range l.segments {
		total += s.size
	}
	for len(l.segments) > 1 && total > maxBytes {
		s := l.segments[0]
		total -= s.size
		s.f.Close()
		os.Remove(s.f.Name())
		l.segments = l.segments[1:]
		removed++
	}
	return removed
}

func (l *FileLog) Close() {
	for _, s := range l.segments {
		s.f.Close()
	}
}

// Segments is the number of segment files.
func (l *FileLog) Segments() int { return len(l.segments) }

// Recovered is how many bytes of torn or corrupt tail were cut at open.
func (l *FileLog) Recovered() int64 { return l.recovered }

// ActiveFile is the path of the segment being written.
func (l *FileLog) ActiveFile() string { return l.active().f.Name() }
