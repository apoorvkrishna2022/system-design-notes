package main

import (
	"errors"
	"maps"
	"testing"
)

func TestBatchIsAllOrNothing(t *testing.T) {
	w := opening()
	want := maps.Clone(w.Balance)
	if err := Transfer("alice", "ghost", 10).Execute(w); err == nil {
		t.Fatal("want error")
	}
	if !maps.Equal(w.Balance, want) {
		t.Fatalf("state leaked: %v", w.Balance)
	}
}

func TestJournalUndoReplay(t *testing.T) {
	in := &Invoker{W: opening()}
	if err := in.Do(Transfer("alice", "bob", 500)); !errors.Is(err, ErrFunds) || len(in.Journal) != 0 {
		t.Fatal("failed command must not be journalled", err)
	}
	if err := in.Do(Transfer("alice", "bob", 40)); err != nil {
		t.Fatal(err)
	}
	r := opening()
	if err := Replay(r, in.Journal); err != nil || !maps.Equal(r.Balance, in.W.Balance) {
		t.Fatal("replay differs", err)
	}
	if err := in.UndoLast(); err != nil || !maps.Equal(in.W.Balance, opening().Balance) {
		t.Fatal("undo failed", err, in.W.Balance)
	}
	if in.UndoLast() == nil {
		t.Fatal("empty undo must fail")
	}
}
