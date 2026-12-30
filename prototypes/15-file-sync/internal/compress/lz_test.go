package compress

import (
	"bytes"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	random := make([]byte, 5000)
	for i := range random {
		random[i] = byte(rand.Uint32())
	}
	text := []byte(strings.Repeat("the quick brown fox ", 500))
	for _, in := range [][]byte{nil, []byte("a"), []byte("abcd"), bytes.Repeat([]byte("z"), 9000), text, random} {
		c := Compress(in)
		out, err := Decompress(c, 1<<20)
		if err != nil || !bytes.Equal(in, out) {
			t.Fatalf("len %d: %v", len(in), err)
		}
		if len(c) > len(in)+5 {
			t.Fatalf("expanded %d -> %d", len(in), len(c))
		}
	}
	if len(Compress(text)) > len(text)/5 {
		t.Fatal("repetitive text should shrink a lot")
	}
}

// Corrupt or hostile input must give errors, never a panic or a huge buffer.
func TestHostileInput(t *testing.T) {
	good := Compress([]byte(strings.Repeat("abcdef", 100)))
	if _, err := Decompress(good, 10); err == nil {
		t.Fatal("size limit ignored")
	}
	for i := 0; i < 20000; i++ {
		b := bytes.Clone(good[:rand.IntN(len(good)+1)])
		if len(b) > 0 {
			b[rand.IntN(len(b))] = byte(rand.Uint32())
		}
		if out, err := Decompress(b, 1<<16); err == nil && len(out) > 1<<16 {
			t.Fatal("limit exceeded")
		}
	}
}
