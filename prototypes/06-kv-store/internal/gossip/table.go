// Package gossip is failure detection by heartbeat exchange. Each node keeps a
// counter per member. Every round it bumps its own and sends its table to a few
// random peers, which keep the larger values. News spreads exponentially with no
// central monitor, and one bad link cannot get a node declared dead, because its
// heartbeat also arrives by other routes.
package gossip

// row is what one node knows about one member.
type row struct {
	heartbeat uint64 // generation<<32 | counter
	at        int    // round when it last increased
}

// Table is one node's membership list.
type Table struct{ rows map[string]row }

// New creates an empty table.
func New() *Table { return &Table{rows: map[string]row{}} }

// Track starts watching a member, giving it the benefit of the doubt.
func (t *Table) Track(member string, round int) {
	r := t.rows[member]
	r.at = round
	t.rows[member] = r
}

// Beat increments the owner's own heartbeat. generation goes up on every
// restart, so a restarted node's counter still beats its old one.
func (t *Table) Beat(self string, generation uint64, round int) {
	t.rows[self] = row{max(t.rows[self].heartbeat+1, generation<<32), round}
}

// SendTo delivers this table to a peer.
func (t *Table) SendTo(peer *Table, round int) {
	for member, mine := range t.rows {
		if mine.heartbeat > peer.rows[member].heartbeat {
			peer.rows[member] = row{mine.heartbeat, round}
		}
	}
}

// Suspects reports whether member has been silent for more than failAfter rounds.
func (t *Table) Suspects(member string, round, failAfter int) bool {
	return round-t.rows[member].at > failAfter
}
