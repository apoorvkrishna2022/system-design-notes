// Package compress is a small LZ77 compressor, the idea behind gzip, LZ4 and
// Snappy: replace a repeated run of bytes with "go back D bytes, copy L".
//
// Frame:  method byte (0 stored, 1 lz) | original length uint32 | body
// Body:   0lllllll          -> l+1 literal bytes follow
//
//	1lllllll dd dd    -> copy l+4 bytes from distance d back
package compress

import (
	"encoding/binary"
	"errors"
)

const (
	minMatch = 4
	maxMatch = 127 + minMatch
	window   = 1<<16 - 1
)

var errBad = errors.New("corrupt compressed data")

// hash4 maps 4 bytes to a table slot (multiplicative hashing).
func hash4(b []byte) uint32 { return binary.LittleEndian.Uint32(b) * 2654435761 >> 18 }

func Compress(src []byte) []byte {
	out := binary.BigEndian.AppendUint32([]byte{1}, uint32(len(src)))
	var table [1 << 14]int // last position+1 where each 4-byte hash was seen
	lit := 0               // start of pending literals
	flush := func(end int) {
		for lit < end {
			n := min(end-lit, 128)
			out = append(append(out, byte(n-1)), src[lit:lit+n]...)
			lit += n
		}
	}
	for i := 0; i+minMatch <= len(src); {
		h := hash4(src[i:])
		prev := table[h] - 1
		table[h] = i + 1
		if prev < 0 || i-prev > window || binary.LittleEndian.Uint32(src[prev:]) != binary.LittleEndian.Uint32(src[i:]) {
			i++
			continue
		}
		n := minMatch // a match may overlap itself; that encodes runs
		for n < maxMatch && i+n < len(src) && src[prev+n] == src[i+n] {
			n++
		}
		flush(i)
		out = binary.BigEndian.AppendUint16(append(out, 0x80|byte(n-minMatch)), uint16(i-prev))
		i += n
		lit = i
	}
	flush(len(src))
	if len(out) >= len(src)+5 { // incompressible (already zipped, video...)
		return append(binary.BigEndian.AppendUint32([]byte{0}, uint32(len(src))), src...)
	}
	return out
}

// Decompress never produces more than max bytes, so a hostile frame cannot
// blow up memory.
func Decompress(f []byte, max int) ([]byte, error) {
	if len(f) < 5 {
		return nil, errBad
	}
	n := int(binary.BigEndian.Uint32(f[1:]))
	body := f[5:]
	if n < 0 || n > max {
		return nil, errBad
	}
	if f[0] == 0 {
		if len(body) != n {
			return nil, errBad
		}
		return append([]byte(nil), body...), nil
	}
	out := make([]byte, 0, n)
	for i := 0; i < len(body); {
		c := int(body[i])
		i++
		if c < 128 {
			if i+c+1 > len(body) || len(out)+c+1 > n {
				return nil, errBad
			}
			out = append(out, body[i:i+c+1]...)
			i += c + 1
			continue
		}
		if i+2 > len(body) {
			return nil, errBad
		}
		length, dist := c&127+minMatch, int(binary.BigEndian.Uint16(body[i:]))
		i += 2
		if dist == 0 || dist > len(out) || len(out)+length > n {
			return nil, errBad
		}
		for j := 0; j < length; j++ { // byte by byte: source may overlap output
			out = append(out, out[len(out)-dist])
		}
	}
	if len(out) != n {
		return nil, errBad
	}
	return out, nil
}
