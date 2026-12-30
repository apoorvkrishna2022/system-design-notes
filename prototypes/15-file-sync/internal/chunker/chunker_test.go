package chunker

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

func TestSplitAndInsertion(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	data := make([]byte, 200_000)
	for i := range data {
		data[i] = byte(r.Uint32())
	}
	shifted := append([]byte("x"), data...)
	cdc := ContentDefined{Min: 1 << 10, Max: 16 << 10, Bits: 12}
	for _, s := range []Splitter{Fixed{4096}, cdc} {
		if !bytes.Equal(bytes.Join(s.Split(data), nil), data) {
			t.Fatalf("%T does not reassemble", s)
		}
	}
	changed := func(s Splitter) (n int) {
		have := map[string]bool{}
		for _, b := range s.Split(data) {
			have[string(b)] = true
		}
		for _, b := range s.Split(shifted) {
			if !have[string(b)] {
				n++
			}
		}
		return n
	}
	if f, c := changed(Fixed{4096}), changed(cdc); f < 40 || c > 2 {
		t.Fatalf("fixed changed %d, content-defined changed %d", f, c)
	}
}
