// Package raft is a deliberately small Raft: the command log is replicated to 3
// or 5 nodes and an entry counts only when a majority has it.
//
// Kept: terms, one vote per term, only an up-to-date node can win, the
// AppendEntries consistency check, commit-by-majority for current-term entries.
// Left out: timers and heartbeats (elections are triggered by hand), persisting
// term/vote/log, log compaction, membership change. RPCs are direct calls, and
// one goroutine drives the group.
package raft

import (
	"errors"
	"slices"

	"prototypes/27-digital-wallet/internal/domain"
)

// Errors returned by Propose.
var (
	ErrNotLeader = errors.New("raft: not the leader")
	ErrNoQuorum  = errors.New("raft: no majority reachable, entry not committed")
)

type entry struct {
	term int
	cmd  *domain.Command // nil is the no-op a new leader appends
}

// Node is one replica.
type Node struct {
	ID, Term int
	State    *domain.State
	Up       bool
	votedFor int
	log      []entry // log[0] is a sentinel so indexes start at 1
	commit   int
	applied  int
	leader   bool
}

// Group is a set of replicas plus the network between them.
type Group struct{ Nodes []*Node }

// New creates n followers.
func New(n int) *Group {
	g := &Group{}
	for i := range n {
		g.Nodes = append(g.Nodes, &Node{ID: i, votedFor: -1, log: []entry{{}}, State: domain.NewState(), Up: true})
	}
	return g
}

// requestVote grants at most one vote per term, and only to a candidate whose
// log is at least as new as ours. Any committed entry is on a majority, so a
// winner is guaranteed to have it.
func (n *Node) requestVote(term, candidate, lastIndex, lastTerm int) bool {
	if term > n.Term {
		n.Term, n.votedFor, n.leader = term, -1, false
	}
	mine := n.log[len(n.log)-1].term
	upToDate := lastTerm > mine || (lastTerm == mine && lastIndex >= len(n.log)-1)
	if term < n.Term || !upToDate || (n.votedFor != -1 && n.votedFor != candidate) {
		return false
	}
	n.votedFor = candidate
	return true
}

// Elect runs an election for node id and reports whether it won.
func (g *Group) Elect(id int) bool {
	c := g.Nodes[id]
	if !c.Up {
		return false
	}
	c.Term++
	c.votedFor, c.leader = id, false
	votes := 1
	for _, n := range g.Nodes {
		if n != c && n.Up && n.requestVote(c.Term, id, len(c.log)-1, c.log[len(c.log)-1].term) {
			votes++
		}
	}
	if votes <= len(g.Nodes)/2 {
		return false
	}
	c.leader = true
	c.log = append(c.log, entry{term: c.Term}) // lets older entries commit
	g.replicate(c)
	return true
}

// appendEntries accepts entries only if our log matches the leader's just before
// them; otherwise the leader steps back and tries an earlier position.
func (n *Node) appendEntries(term, prevIndex, prevTerm int, entries []entry, commit int) bool {
	if term < n.Term {
		return false
	}
	if term > n.Term {
		n.Term, n.votedFor = term, -1
	}
	n.leader = false
	if prevIndex >= len(n.log) || n.log[prevIndex].term != prevTerm {
		return false
	}
	for i, e := range entries {
		at := prevIndex + 1 + i
		if at < len(n.log) && n.log[at].term != e.term {
			n.log = n.log[:at] // conflicting uncommitted tail is discarded
		}
		if at >= len(n.log) {
			n.log = append(n.log, e)
		}
	}
	n.advance(min(commit, prevIndex+len(entries)))
	return true
}

// advance applies newly committed entries to the node's state machine.
func (n *Node) advance(commit int) {
	n.commit = max(n.commit, commit)
	for n.applied < n.commit {
		n.applied++
		if c := n.log[n.applied].cmd; c != nil {
			if e, _ := n.State.Handle(*c); e != nil {
				n.State.Apply(*e)
			}
		}
	}
}

// send brings one follower up to date.
func (n *Node) send(f *Node) bool {
	for next := len(n.log); next > 0 && f.Term <= n.Term; next-- {
		if f.appendEntries(n.Term, next-1, n.log[next-1].term, slices.Clone(n.log[next:]), n.commit) {
			return true
		}
	}
	return false
}

// replicate pushes the log, commits what a majority holds, then tells followers.
func (g *Group) replicate(l *Node) bool {
	acks := 1
	for _, f := range g.Nodes {
		if f != l && f.Up && l.send(f) {
			acks++
		}
	}
	if acks <= len(g.Nodes)/2 {
		return false
	}
	l.advance(len(l.log) - 1)
	for _, f := range g.Nodes {
		if f != l && f.Up {
			l.send(f)
		}
	}
	return true
}

// Propose asks node id to replicate a command. Success means it is committed.
func (g *Group) Propose(id int, c domain.Command) error {
	n := g.Nodes[id]
	if !n.Up || !n.leader {
		return ErrNotLeader
	}
	n.log = append(n.log, entry{n.Term, &c})
	if !g.replicate(n) {
		return ErrNoQuorum
	}
	return nil
}
