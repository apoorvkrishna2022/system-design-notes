package repository

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"prototypes/24-object-storage/internal/checksum"
	"prototypes/24-object-storage/internal/domain"
)

// SegmentStore never creates one file per object. Millions of tiny files waste
// a whole filesystem block and an inode each. Instead every blob is APPENDED to
// the current large segment file, and an index remembers where it landed:
//
//	object_mapping: blobID -> (segment file, offset, length)
//
// The index stands for the per-node SQLite database in the chapter. Each record
// on disk is [4B id length][id][4B data length][4B CRC][data], so the index
// could be rebuilt by scanning the segments.
type SegmentStore struct {
	dir   string
	limit int64

	mu     sync.Mutex // appends to a segment must be serialised
	index  map[string]location
	active int
	size   map[int]int64 // bytes written per segment
}

type location struct {
	seg    int
	offset int64 // of the data, after the header
	length int
	crc    uint32
}

func NewSegmentStore(dir string, segmentLimit int64) (*SegmentStore, error) {
	s := &SegmentStore{dir: dir, limit: segmentLimit, index: map[string]location{}, size: map[int]int64{}}
	return s, os.MkdirAll(dir, 0o755)
}

func (s *SegmentStore) path(seg int) string {
	return filepath.Join(s.dir, fmt.Sprintf("seg-%05d.dat", seg))
}

func (s *SegmentStore) Put(id string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.append(id, data)
}

func (s *SegmentStore) append(id string, data []byte) error {
	// Seal a full segment and start a new one. A sealed file never changes.
	if s.size[s.active] > 0 && s.size[s.active]+int64(len(data)) > s.limit {
		s.active++
	}
	sum := checksum.CRC32C(data)
	rec := binary.BigEndian.AppendUint32(nil, uint32(len(id)))
	rec = append(rec, id...)
	rec = binary.BigEndian.AppendUint32(rec, uint32(len(data)))
	rec = binary.BigEndian.AppendUint32(rec, sum)
	header := len(rec)
	rec = append(rec, data...)

	f, err := os.OpenFile(s.path(s.active), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(rec)
	// Production fsyncs (or group-commits) here before acknowledging.
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	s.index[id] = location{s.active, s.size[s.active] + int64(header), len(data), sum}
	s.size[s.active] += int64(len(rec))
	return nil
}

// Get verifies the checksum before returning, so silent disk corruption is
// never passed on to a client.
func (s *SegmentStore) Get(id string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read(id)
}

func (s *SegmentStore) read(id string) ([]byte, error) {
	loc, ok := s.index[id]
	if !ok {
		return nil, domain.ErrNoBlob
	}
	f, err := os.Open(s.path(loc.seg))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, loc.length)
	if _, err := f.ReadAt(buf, loc.offset); err != nil {
		return nil, err
	}
	if checksum.CRC32C(buf) != loc.crc {
		return nil, domain.ErrCorrupt
	}
	return buf, nil
}

// Delete only forgets the index entry. The bytes stay until compaction,
// because you cannot cut a hole out of the middle of a file.
func (s *SegmentStore) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.index, id)
}

// Retain forgets every blob that is not in keep.
func (s *SegmentStore) Retain(keep map[string]bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.index {
		if !keep[id] {
			delete(s.index, id)
		}
	}
}

func (s *SegmentStore) Corrupt(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	loc, ok := s.index[id]
	if !ok {
		return domain.ErrNoBlob
	}
	return flipByte(s.path(loc.seg), loc.offset)
}

// flipByte damages one byte of a file (fault injection).
func flipByte(path string, off int64) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	var b [1]byte
	if _, err := f.ReadAt(b[:], off); err != nil {
		return err
	}
	b[0] ^= 0xff
	_, err = f.WriteAt(b[:], off)
	return err
}

func (s *SegmentStore) Usage() (total int64, files int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, n := range s.size {
		total += n
	}
	return total, len(s.size)
}

// Compact copies the live blobs of mostly-dead segments to the active segment,
// repoints the index and removes the old file. A crash half way is safe because
// the old file is deleted only after every live blob has a new home.
func (s *SegmentStore) Compact(minLive float64) (reclaimed int64, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	live := map[int]int64{}
	bySeg := map[int][]string{}
	for id, loc := range s.index {
		live[loc.seg] += int64(loc.length + 12 + len(id))
		bySeg[loc.seg] = append(bySeg[loc.seg], id)
	}
	if s.size[s.active] > 0 {
		s.active++ // seal the active segment so it can be compacted too
	}
	var victims []int
	for seg, total := range s.size {
		if float64(live[seg]) < minLive*float64(total) {
			victims = append(victims, seg)
		}
	}
	sort.Ints(victims)
	for _, seg := range victims {
		ids := bySeg[seg]
		sort.Strings(ids)
		for _, id := range ids {
			data, err := s.read(id)
			if errors.Is(err, domain.ErrCorrupt) {
				delete(s.index, id) // never copy bad bytes forward; repair restores it
				continue
			}
			if err != nil {
				return reclaimed, err
			}
			if err := s.append(id, data); err != nil {
				return reclaimed, err
			}
		}
		if err := os.Remove(s.path(seg)); err != nil {
			return reclaimed, err
		}
		reclaimed += s.size[seg] - live[seg]
		delete(s.size, seg)
	}
	return reclaimed, nil
}
