package repository

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"

	"prototypes/20-metrics-monitoring/internal/checksum"
	"prototypes/20-metrics-monitoring/internal/domain"
)

// DurableStore makes the in-memory store survive a crash: every sample is also
// appended to a write-ahead log, which is replayed at startup.
//
//	frame : u32 length | u32 crc | payload
//	series: 'S' | u32 id | labels as JSON      (written once per series)
//	sample: 'P' | u32 id | i64 time | u64 value bits
//
// A real TSDB also writes compressed blocks to disk and then deletes the old
// WAL; here the log simply grows.
type DurableStore struct {
	*CompressedStore
	f *os.File
}

func frame(dst, payload []byte) []byte {
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(payload)))
	dst = binary.BigEndian.AppendUint32(dst, checksum.CRC32(payload))
	return append(dst, payload...)
}

// WALPath is the log file inside dir.
func WALPath(dir string) string { return filepath.Join(dir, "wal") }

// OpenDurableStore replays the log in dir and cuts off any damaged tail.
func OpenDurableStore(dir string, maxSeriesPerMetric int) (*DurableStore, error) {
	f, err := os.OpenFile(WALPath(dir), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(f.Name())
	if err != nil {
		f.Close()
		return nil, err
	}
	d := &DurableStore{NewCompressedStore(maxSeriesPerMetric), f}
	good := 0
	ids := map[uint32]domain.Labels{}
	for len(data)-good >= 8 {
		n := int(binary.BigEndian.Uint32(data[good:]))
		if n < 5 || good+8+n > len(data) {
			break
		}
		p := data[good+8 : good+8+n]
		if checksum.CRC32(p) != binary.BigEndian.Uint32(data[good+4:]) {
			break
		}
		id := binary.BigEndian.Uint32(p[1:])
		switch {
		case p[0] == 'S':
			var l domain.Labels
			if json.Unmarshal(p[5:], &l) == nil {
				ids[id] = l
			}
		case p[0] == 'P' && n == 21 && ids[id] != nil:
			d.append(ids[id], domain.Sample{T: int64(binary.BigEndian.Uint64(p[5:])),
				V: math.Float64frombits(binary.BigEndian.Uint64(p[13:]))})
		}
		good += 8 + n
	}
	if err := f.Truncate(int64(good)); err != nil {
		f.Close()
		return nil, err
	}
	_, err = f.Seek(int64(good), 0)
	return d, err
}

// Append applies the sample and logs it before returning success.
func (d *DurableStore) Append(l domain.Labels, s domain.Sample) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	id, created, err := d.append(l, s)
	if err != nil {
		return err
	}
	var buf []byte
	if created {
		b, err := json.Marshal(l)
		if err != nil {
			return err
		}
		buf = frame(buf, append(binary.BigEndian.AppendUint32([]byte{'S'}, uint32(id)), b...))
	}
	p := binary.BigEndian.AppendUint32([]byte{'P'}, uint32(id))
	p = binary.BigEndian.AppendUint64(p, uint64(s.T))
	_, err = d.f.Write(frame(buf, binary.BigEndian.AppendUint64(p, math.Float64bits(s.V))))
	return err
}

func (d *DurableStore) Close() error { return d.f.Close() }
