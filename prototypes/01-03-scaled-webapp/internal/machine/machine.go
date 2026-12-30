// Package machine simulates a server's limited capacity.
package machine

import "time"

// Machine models a server with a fixed number of cores. Work "costs" time on a
// core; when all cores are busy, requests queue. This is what makes the
// measurements in the demo behave like real capacity limits.
type Machine struct{ cores chan struct{} }

func New(cores int) *Machine { return &Machine{cores: make(chan struct{}, cores)} }

// Run occupies one core for d.
func (m *Machine) Run(d time.Duration) {
	m.cores <- struct{}{}
	time.Sleep(d)
	<-m.cores
}

// Simulated costs of one request.
const (
	WebCPU    = 4 * time.Millisecond  // parse, auth, render
	DBRead    = 4 * time.Millisecond  // index lookup + disk read
	DBWrite   = 5 * time.Millisecond  // log append + index update
	Thumbnail = 30 * time.Millisecond // media processing
)
