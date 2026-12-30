package commitlog

import (
	"path/filepath"
	"testing"
)

func TestTornRecordDisappears(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	var got []string
	open := func() *Log {
		got = nil
		l, err := Open(path, func(p []byte) error { got = append(got, string(p)); return nil })
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	l := open()
	l.Append([]byte("one"))
	l.AppendTorn([]byte("two-half-written"))
	l.Close()
	l = open()
	l.Append([]byte("three"))
	l.Close()
	open().Close()
	if len(got) != 2 || got[0] != "one" || got[1] != "three" {
		t.Fatal(got)
	}
}
