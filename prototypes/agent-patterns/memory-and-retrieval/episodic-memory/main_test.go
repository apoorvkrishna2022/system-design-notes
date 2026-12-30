package main

import (
	"context"
	"io"
	"slices"
	"testing"
)

func TestLessonChangesBehaviour(t *testing.T) {
	eps, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(eps[0].Actions, []string{"flash_firmware", "charge", "flash_firmware"}) || eps[0].Lesson == "" {
		t.Fatalf("first: %+v", eps[0])
	}
	if !slices.Equal(eps[1].Actions, []string{"charge", "flash_firmware"}) || !eps[1].Succeeded {
		t.Fatalf("second: %+v", eps[1])
	}
}

func TestRecall(t *testing.T) {
	r := &memoryEpisodes{}
	r.Add(Episode{Task: "update firmware on unit", Importance: 9, Lesson: "old but important"})
	r.Add(Episode{Task: "update firmware on unit", Importance: 1, Lesson: "newer, minor"})
	r.Add(Episode{Task: "write a poem about autumn", Importance: 10})
	got := recall(r, "update firmware on unit 7", 5)
	if len(got) != 2 || got[0].Lesson != "old but important" {
		t.Fatalf("%+v", got)
	}
}
