package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestHeapOrderDedupCap(t *testing.T) {
	q := newQueue()
	for i, p := range []int{2, 5, 1, 5, 3, 4} {
		if err := q.Add(Task{Title: fmt.Sprint("t", i), Priority: p}); err != nil {
			t.Fatal(err)
		}
	}
	if err := q.Add(Task{Title: "extra"}); !errors.Is(err, ErrFull) {
		t.Fatal(err)
	}
	if err := q.Add(Task{Title: " T0 "}); !errors.Is(err, ErrDuplicate) {
		t.Fatal(err)
	}
	q.Reprioritise(map[string]int{"t2": 9, "ghost": 100})
	var got []string
	for {
		x, ok := q.Pop()
		if !ok {
			break
		}
		got = append(got, x.Title)
	}
	if s := strings.Join(got, " "); s != "t2 t1 t3 t5 t4 t0" {
		t.Fatal(s)
	}
}

func TestRuns(t *testing.T) {
	res, err := (&Agent{Model: finishing(), Queue: newQueue()}).Run(context.Background(), objective)
	if err != nil || len(res) != 3 || !strings.HasPrefix(res[1], "collect changes") {
		t.Fatal(res, err)
	}
	res, err = (&Agent{Model: endless(), Queue: newQueue()}).Run(context.Background(), objective)
	if err == nil || len(res) != maxRounds {
		t.Fatal(len(res), err)
	}
}
