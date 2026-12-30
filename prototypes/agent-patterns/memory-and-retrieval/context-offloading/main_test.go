package main

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
)

func TestOffloading(t *testing.T) {
	inline, off, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(off.Answer, "wheel blocked") || off.Errors != 1 || off.LargestInput*5 > inline.LargestInput {
		t.Fatalf("inline %+v offloaded %+v", inline, off)
	}
}

func TestStoreRefusesEscapes(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s := &dirStore{root: root}
	for _, name := range []string{"../x", "/etc/hosts", "a/../../x"} {
		if _, err := s.Grep(name, "a"); err == nil {
			t.Errorf("read %q", name)
		}
	}
	if _, err := s.Lines("x", 0, 1000); err == nil {
		t.Error("bad range accepted")
	}
}
