package raft

import (
	"errors"
	"testing"

	"prototypes/27-digital-wallet/internal/domain"
)

func TestCommittedEntriesSurviveLeaderChange(t *testing.T) {
	g := New(3)
	if !g.Elect(0) {
		t.Fatal("no leader")
	}
	cmd := func(id string) domain.Command { return domain.Command{TxID: id, To: "a", Amount: 1} }
	if err := g.Propose(0, cmd("1")); err != nil {
		t.Fatal(err)
	}
	g.Nodes[2].Up = false
	if err := g.Propose(0, cmd("2")); err != nil {
		t.Fatal(err)
	}
	g.Nodes[1].Up = false
	if err := g.Propose(0, cmd("3")); !errors.Is(err, ErrNoQuorum) {
		t.Fatal(err)
	}
	g.Nodes[0].Up, g.Nodes[1].Up, g.Nodes[2].Up = false, true, true
	if g.Elect(2) {
		t.Fatal("stale node won")
	}
	if !g.Elect(1) {
		t.Fatal("up-to-date node lost")
	}
	if err := g.Propose(1, cmd("4")); err != nil {
		t.Fatal(err)
	}
	g.Nodes[0].Up = true
	if err := g.Propose(0, cmd("z")); err == nil {
		t.Fatal("deposed leader committed")
	}
	g.Elect(1)
	for _, n := range g.Nodes { // uncommitted "3" and "z" are gone everywhere
		if n.State.Balances["a"] != 3 || n.State.Hash() != g.Nodes[0].State.Hash() {
			t.Fatal(n.ID, n.State.Balances)
		}
	}
}
