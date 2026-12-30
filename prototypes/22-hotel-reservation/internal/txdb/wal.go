package txdb

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"prototypes/22-hotel-reservation/internal/hashfn"
)

// Write-ahead log: the durability half of ACID. A commit is first appended (and
// fsynced) here and only then applied to the in-memory tables. After a crash the
// tables are rebuilt by replaying the log.
//
// One commit = one line = "<checksum> <json of all its writes>\n". Because a
// whole transaction is one record, replay applies all of it or none of it
// (atomicity). A crash in the middle of an append leaves a torn last line whose
// checksum does not match, so it is discarded.

type write struct {
	Key string          `json:"k"`
	Val json.RawMessage `json:"v"`
}

type WAL struct {
	f    *os.File
	sync bool
}

// OpenWAL replays path into apply and returns a log ready for appending.
func OpenWAL(path string, fsync bool, apply func([]write)) (*WAL, int, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, 0, err
	}
	r := bufio.NewReader(f)
	var good int64 // bytes of intact records
	n := 0
	for {
		line, err := r.ReadString('\n')
		if err != nil { // EOF: anything left over has no newline, so it is torn
			break
		}
		sum, body, ok := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		want, perr := strconv.ParseUint(sum, 16, 64)
		var ws []write
		if !ok || perr != nil || want != hashfn.FNV1a([]byte(body)) || json.Unmarshal([]byte(body), &ws) != nil {
			break
		}
		apply(ws)
		good += int64(len(line))
		n++
	}
	if err := f.Truncate(good); err != nil {
		return nil, 0, err
	}
	if _, err := f.Seek(good, io.SeekStart); err != nil {
		return nil, 0, err
	}
	return &WAL{f: f, sync: fsync}, n, nil
}

func (w *WAL) Append(ws []write) error {
	body, err := json.Marshal(ws)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w.f, "%x %s\n", hashfn.FNV1a(body), body); err != nil {
		return err
	}
	if w.sync {
		return w.f.Sync() // until this returns, the OS may still hold it in RAM
	}
	return nil
}

func (w *WAL) Close() error { return w.f.Close() }
