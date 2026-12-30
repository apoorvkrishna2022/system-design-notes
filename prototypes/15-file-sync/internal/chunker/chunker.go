// Package chunker splits files into blocks. Two splitters implement the same
// interface so their effect on delta sync can be compared directly.
package chunker

type Splitter interface {
	Split(data []byte) [][]byte
}

// Fixed cuts every Size bytes (the chapter's 4 MB blocks, scaled down here).
// Weakness: insert one byte at the front and EVERY later block shifts, so
// every block looks new.
type Fixed struct{ Size int }

func (f Fixed) Split(data []byte) (out [][]byte) {
	for len(data) > f.Size {
		out, data = append(out, data[:f.Size]), data[f.Size:]
	}
	if len(data) > 0 {
		out = append(out, data)
	}
	return out
}

// ContentDefined cuts where the CONTENT says so. A rolling "gear" hash of the
// last 64 bytes is updated per byte (h = h<<1 + gear[b]; older bytes fall off
// the top). A boundary is declared when the top bits of h are zero. Because
// boundaries depend only on nearby bytes, an insertion disturbs one or two
// blocks and then the cuts line up with the old ones again.
type ContentDefined struct {
	Min, Max int
	Bits     int // a boundary every 2^Bits bytes on average (after Min)
}

var gear [256]uint64

func init() { // fixed pseudo-random table (splitmix64): all devices must agree
	x := uint64(1)
	for i := range gear {
		x += 0x9e3779b97f4a7c15
		z := x
		z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
		z = (z ^ z>>27) * 0x94d049bb133111eb
		gear[i] = z ^ z>>31
	}
}

func (c ContentDefined) Split(data []byte) (out [][]byte) {
	mask := ^uint64(0) << (64 - c.Bits)
	for len(data) > 0 {
		cut := min(len(data), c.Max)
		var h uint64
		for i := 0; i < cut; i++ {
			h = h<<1 + gear[data[i]]
			if i+1 >= c.Min && h&mask == 0 {
				cut = i + 1
				break
			}
		}
		out, data = append(out, data[:cut]), data[cut:]
	}
	return out
}
