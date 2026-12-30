package marketdata

// The feed imitates multicast over an unreliable network (UDP): each packet is
// sent once to everybody and may be lost. Packets are numbered, so a receiver
// notices a gap and asks the retransmission buffer for the missing ones.

import "prototypes/28-stock-exchange/internal/domain"

const retain = 4096

// Packet is one numbered market data message.
type Packet struct {
	Seq   uint64
	Event domain.Event
}

// Feed fans packets out and keeps recent ones for retransmission.
type Feed struct {
	seq    uint64
	recent [retain]Packet
	subs   []*Subscriber
}

// Subscriber receives packets and puts them back in order.
type Subscriber struct {
	// Lose decides which packets the network drops for this receiver.
	Lose     func(seq uint64) bool
	Received []uint64 // sequence numbers delivered in order
	Gaps     int      // packets recovered by retransmission
	Lost     int      // too old to recover: a snapshot would be needed
}

// Subscribe joins the group from the next packet on.
func (f *Feed) Subscribe(s *Subscriber) { f.subs = append(f.subs, s) }

func (f *Feed) send(e domain.Event) {
	f.seq++
	p := Packet{f.seq, e}
	f.recent[p.Seq%retain] = p
	for _, s := range f.subs {
		if s.Lose == nil || !s.Lose(p.Seq) {
			f.deliver(s, p)
		}
	}
}

// Heartbeat announces the latest sequence number. A gap is only visible when
// something later arrives, so without it a lost LAST packet would go unnoticed
// until the next trade.
func (f *Feed) Heartbeat() {
	for _, s := range f.subs {
		if n := len(s.Received); n > 0 {
			f.fill(s, s.Received[n-1]+1, f.seq+1)
		}
	}
}

// fill requests retransmission of the packets in [from, to).
func (f *Feed) fill(s *Subscriber, from, to uint64) {
	for ; from < to; from++ {
		if old := f.recent[from%retain]; old.Seq == from {
			s.Received = append(s.Received, old.Seq)
			s.Gaps++
		} else {
			s.Lost++
		}
	}
}

func (f *Feed) deliver(s *Subscriber, p Packet) {
	next := p.Seq
	if n := len(s.Received); n > 0 {
		next = s.Received[n-1] + 1
	}
	f.fill(s, next, p.Seq) // no-op unless there is a gap
	s.Received = append(s.Received, p.Seq)
}
