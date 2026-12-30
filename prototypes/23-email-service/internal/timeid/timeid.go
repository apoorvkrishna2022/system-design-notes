// Package timeid makes time-sortable unique IDs ("timeuuid").
package timeid

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// An ID begins with its creation time, so sorting IDs as strings sorts by time,
// and the database's clustering order gives "newest first" for free. A counter
// orders IDs within a millisecond and a random tail separates machines.

var gen struct {
	sync.Mutex
	ms  int64
	seq int
}

func New() string {
	gen.Lock()
	defer gen.Unlock()
	if now := time.Now().UnixMilli(); now > gen.ms {
		gen.ms, gen.seq = now, 0
	} else {
		gen.seq++ // same millisecond (or the clock went backwards)
	}
	return fmt.Sprintf("%012x-%06x-%04x", gen.ms, gen.seq, rand.N(0x10000))
}
