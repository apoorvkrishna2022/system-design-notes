package wal

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestTornRecordIsDroppedAndLaterAppendsSurvive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w")
	replay := func() (*WAL, []string) {
		var got []string
		w, err := Open(path, func(b []byte) { got = append(got, string(b)) })
		if err != nil {
			t.Fatal(err)
		}
		return w, got
	}
	w, _ := replay()
	w.Append([]byte("one"))
	w.WriteRaw([]byte{9, 0, 0, 0, 1}) // half a record
	w.Close()
	w, got := replay()
	w.Append([]byte("two"))
	w.Close()
	w, got2 := replay()
	w.Close()
	if !slices.Equal(got, []string{"one"}) || !slices.Equal(got2, []string{"one", "two"}) {
		t.Fatal(got, got2)
	}
}
