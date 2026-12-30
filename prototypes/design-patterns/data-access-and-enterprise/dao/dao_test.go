package main

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestDAOs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.csv")
	file, err := OpenCSVDAO(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []DeviceTokenDAO{NewMemoryDAO(), file} {
		d.Upsert(Token{"a,\"b\"", "u", "ios"})
		d.Upsert(Token{"gone", "u", "ios"})
		sent, pruned, err := notify(d, "u", map[string]bool{"gone": true})
		if sent != 1 || pruned != 1 || err != nil {
			t.Fatal(sent, pruned, err)
		}
		if _, err := d.Get("gone"); !errors.Is(err, ErrNotFound) {
			t.Fatal(err)
		}
	}
	again, err := OpenCSVDAO(path)
	if err != nil {
		t.Fatal(err)
	}
	if tok, err := again.Get("a,\"b\""); err != nil || tok.UserID != "u" {
		t.Fatal(tok, err)
	}
}
