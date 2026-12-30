package repository

import (
	"path/filepath"
	"testing"
)

func TestHighWater(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mark")
	for _, r := range []HighWaterRepository{NewMemoryHighWater(), NewFileHighWater(path)} {
		if v, err := r.Load(); v != 0 || err != nil {
			t.Fatal("fresh repository must be 0", v, err)
		}
		if err := r.Save(42); err != nil {
			t.Fatal(err)
		}
		if v, err := r.Load(); v != 42 || err != nil {
			t.Fatal(v, err)
		}
	}
	if v, _ := NewFileHighWater(path).Load(); v != 42 {
		t.Fatal("file must survive reopening")
	}
}
