package lsm

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"

	"prototypes/06-kv-store/internal/bloom"
)

// An SSTable (Sorted String Table) is an immutable file of records in key
// order:
//
//	records... | bloom filter bits | footer: dataLen(8) bloomLen(8)
//
// Because it is sorted we only remember every 16th key (a sparse index) in
// memory, seek to the block that could hold the key, and scan it.
const (
	indexEvery = 16
	footerSize = 16
)

type indexEntry struct {
	key    string
	offset int64
}

type sstable struct {
	path    string
	f       *os.File
	index   []indexEntry
	filter  *bloom.Filter
	dataLen int64
}

// writeSSTable stores sorted records. It writes a temp file and renames it, so
// a crash never leaves a half-written table under the real name.
func writeSSTable(path string, recs []record) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	filter := bloom.New(len(recs))
	var dataLen int64
	var buf []byte
	for _, r := range recs {
		filter.Add(r.key)
		buf = appendRecord(buf[:0], r)
		dataLen += int64(len(buf))
		if _, err := w.Write(buf); err != nil {
			return err
		}
	}
	w.Write(filter.Bits)
	w.Write(binary.LittleEndian.AppendUint64(nil, uint64(dataLen)))
	w.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(filter.Bits))))
	if err := w.Flush(); err != nil { // bufio remembers any earlier error
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// openSSTable loads the Bloom filter and rebuilds the sparse index.
func openSSTable(path string) (*sstable, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	t := &sstable{path: path, f: f}
	if err := t.load(); err != nil {
		f.Close()
		return nil, err
	}
	return t, nil
}

func (t *sstable) load() error {
	info, err := t.f.Stat()
	if err != nil {
		return err
	}
	var foot [footerSize]byte
	if info.Size() < footerSize {
		return errCorrupt
	}
	if _, err := t.f.ReadAt(foot[:], info.Size()-footerSize); err != nil {
		return err
	}
	t.dataLen = int64(binary.LittleEndian.Uint64(foot[:8]))
	bloomLen := int64(binary.LittleEndian.Uint64(foot[8:]))
	if t.dataLen < 0 || bloomLen <= 0 || t.dataLen+bloomLen+footerSize != info.Size() {
		return errCorrupt
	}
	t.filter = &bloom.Filter{Bits: make([]byte, bloomLen)}
	if _, err := t.f.ReadAt(t.filter.Bits, t.dataLen); err != nil {
		return err
	}
	var off int64
	i := 0
	return t.scan(0, func(r record, n int) bool {
		if i%indexEvery == 0 {
			t.index = append(t.index, indexEntry{r.key, off})
		}
		off += int64(n)
		i++
		return true
	})
}

// scan reads records starting at offset until fn returns false.
func (t *sstable) scan(offset int64, fn func(r record, size int) bool) error {
	br := bufio.NewReader(io.NewSectionReader(t.f, offset, t.dataLen-offset))
	for {
		r, n, err := readRecord(br)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if !fn(r, n) {
			return nil
		}
	}
}

// blockFor binary-searches the sparse index for the last entry <= key.
func (t *sstable) blockFor(key string) int64 {
	lo, hi := 0, len(t.index)
	for lo < hi {
		mid := (lo + hi) / 2
		if t.index[mid].key <= key {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == 0 {
		return 0
	}
	return t.index[lo-1].offset
}

func (t *sstable) get(key string) (rec record, found bool, err error) {
	err = t.scan(t.blockFor(key), func(r record, _ int) bool {
		if r.key == key {
			rec, found = r, true
		}
		return r.key < key // sorted: stop as soon as we pass it
	})
	return rec, found, err
}
