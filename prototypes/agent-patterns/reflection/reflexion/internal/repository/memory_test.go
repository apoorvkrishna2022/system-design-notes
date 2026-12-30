package repository

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.json")
	m := NewFile(path, 2)
	for _, l := range []string{"a", "b", strings.Repeat("c", 500)} {
		if err := m.Add("t", l); err != nil {
			t.Fatal(err)
		}
	}
	got, err := NewFile(path, 2).Lessons("t")
	if err != nil || len(got) != 2 || got[0] != "b" || len(got[1]) != maxLesson {
		t.Fatal(got, err)
	}
}
