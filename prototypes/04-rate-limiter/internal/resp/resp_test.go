package resp

import (
	"bufio"
	"slices"
	"strings"
	"testing"
)

func reader(s string) *bufio.Reader { return bufio.NewReader(strings.NewReader(s)) }

func TestRoundTripBinarySafe(t *testing.T) {
	want := []string{"SET", "k", "line1\r\n*2\r\nline2"}
	got, err := ReadCommand(reader(string(Command(want...))))
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("%q %v", got, err)
	}
	rep, err := ReadReply(reader(Ints(1, 2, 3)))
	if err != nil || !slices.Equal(rep.List, []int64{1, 2, 3}) {
		t.Fatalf("%+v %v", rep, err)
	}
}

func TestRejectsMalformedInput(t *testing.T) {
	for _, s := range []string{"GET k\r\n", "*-1\r\n", "*1000000000\r\n", "*1\r\n$999999999\r\n", "*1\r\n$-5\r\n"} {
		if _, err := ReadCommand(reader(s)); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
