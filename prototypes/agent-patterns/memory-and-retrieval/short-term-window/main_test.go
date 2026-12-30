package main

import (
	"context"
	"io"
	"strings"
	"testing"

	"prototypes/agent-patterns/memory-and-retrieval/internal/history"
)

func TestWindows(t *testing.T) {
	r, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if r[1].Err == nil {
		t.Error("naive cut should orphan a tool result")
	}
	if r[2].Err != nil || strings.Contains(r[2].Answer, "A-17") {
		t.Errorf("window should be valid but forgetful: %+v", r[2])
	}
	if !strings.Contains(r[3].Answer, "A-17") {
		t.Errorf("pinned: %+v", r[3])
	}
}

func TestEveryLimitIsValid(t *testing.T) {
	for limit := -5; limit < 250; limit++ {
		for _, pin := range []bool{true, false} {
			if err := history.Valid(window(conversation(), limit, pin)); err != nil {
				t.Fatal(limit, pin, err)
			}
		}
	}
}
