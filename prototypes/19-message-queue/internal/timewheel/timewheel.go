// Package timewheel is a hierarchical timing wheel for delayed messages.
package timewheel

// Delayed messages need a structure that holds millions of timers cheaply.
// A sorted list or heap costs O(log n) per timer. A TIMING WHEEL costs O(1):
// it is a ring of buckets, one bucket per tick, like the second hand of a
// clock. Delays longer than one turn go into a coarser wheel (the minute hand);
// when that bucket comes up, its timers are pushed down into the finer wheel.

type timer struct {
	due int64 // tick at which to fire
	fn  func()
}

// Wheel is a hierarchical timing wheel.
type Wheel struct {
	size    int64
	now     int64       // current tick
	levels  [][][]timer // levels[l][slot]; one slot of level l spans size^l ticks
	pending int
}

// New builds a wheel.
func New(size, levels int) *Wheel {
	w := &Wheel{size: int64(size)}
	for range levels {
		w.levels = append(w.levels, make([][]timer, size))
	}
	return w
}

// Schedule runs fn after delay ticks (at least 1).
func (w *Wheel) Schedule(delay int64, fn func()) {
	w.pending++
	w.place(timer{due: w.now + max(delay, 1), fn: fn})
}

// place picks the finest level whose range still covers the remaining time.
func (w *Wheel) place(t timer) {
	span := int64(1) // ticks per slot at this level
	for l := range w.levels {
		if t.due-w.now < span*w.size || l == len(w.levels)-1 {
			slot := (t.due / span) % w.size
			w.levels[l][slot] = append(w.levels[l][slot], t)
			return
		}
		span *= w.size
	}
}

// Advance moves the clock forward and fires everything that became due.
func (w *Wheel) Advance(ticks int64) {
	for range ticks {
		w.now++
		// Cascade coarse buckets first, coarsest at the top.
		span := int64(1)
		for range len(w.levels) - 1 {
			span *= w.size
		}
		for l := len(w.levels) - 1; l > 0; l-- {
			if w.now%span == 0 {
				w.drain(l, (w.now/span)%w.size)
			}
			span /= w.size
		}
		w.drain(0, w.now%w.size)
	}
}

func (w *Wheel) drain(level int, slot int64) {
	bucket := w.levels[level][slot]
	w.levels[level][slot] = nil
	for _, t := range bucket {
		if t.due <= w.now {
			w.pending--
			t.fn()
		} else {
			w.place(t) // not yet: move to a finer (or the same) wheel
		}
	}
}

// Now is the current tick; Pending the number of timers not yet fired.
func (w *Wheel) Now() int64   { return w.now }
func (w *Wheel) Pending() int { return w.pending }
