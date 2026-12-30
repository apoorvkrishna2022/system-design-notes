package gorilla

import "errors"

// Gorilla compression saves fractions of a byte per sample, so it needs to
// write individual BITS. Bytes are filled from the most significant bit down.

type bitWriter struct {
	b    []byte
	free uint8 // unused bits left in the last byte
}

// write appends the low n bits of v.
func (w *bitWriter) write(v uint64, n int) {
	for n > 0 {
		if w.free == 0 {
			w.b = append(w.b, 0)
			w.free = 8
		}
		take := min(n, int(w.free))
		piece := byte(v>>(n-take)) & byte(1<<take-1)
		w.b[len(w.b)-1] |= piece << (int(w.free) - take)
		w.free -= uint8(take)
		n -= take
	}
}

type bitReader struct {
	b   []byte
	pos int // bit position
	err error
}

func (r *bitReader) read(n int) (v uint64) {
	for n > 0 {
		if r.pos/8 >= len(r.b) {
			r.err = errors.New("chunk truncated")
			return 0
		}
		avail := 8 - r.pos%8
		take := min(n, avail)
		piece := (r.b[r.pos/8] >> (avail - take)) & byte(1<<take-1)
		v = v<<take | uint64(piece)
		r.pos += take
		n -= take
	}
	return v
}
