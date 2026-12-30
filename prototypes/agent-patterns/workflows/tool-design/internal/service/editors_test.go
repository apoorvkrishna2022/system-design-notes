package service

import (
	"testing"

	"prototypes/agent-patterns/workflows/tool-design/internal/repository"
)

func TestStrictRejectsAndLeavesFileAlone(t *testing.T) {
	files := repository.NewMemory(map[string]string{"/a": "x x"})
	s := Strict{files}
	for _, c := range [][3]string{{"a", "x x", "y"}, {"/a", "x", "y"}, {"/a", "", "y"}, {"/a", "z", "y"}, {"/b", "x", "y"}} {
		if _, err := s.Edit(c[0], c[1], c[2]); err == nil {
			t.Errorf("accepted %q", c)
		}
	}
	if got, _ := files.Read("/a"); got != "x x" {
		t.Fatal(got)
	}
	if _, err := s.Edit("/a", "x x", "y"); err != nil {
		t.Fatal(err)
	}
}

func TestSloppyEditsTheWrongFile(t *testing.T) {
	files := repository.NewMemory(map[string]string{"/c": "1", "/t/c": "11"})
	files.Chdir("/t")
	if _, err := (Sloppy{files}).Edit("c", "1", "5"); err != nil {
		t.Fatal(err)
	}
	if prod, _ := files.Read("/c"); prod != "1" {
		t.Fatal(prod)
	}
	if got, _ := files.Read("/t/c"); got != "55" {
		t.Fatal(got)
	}
}
