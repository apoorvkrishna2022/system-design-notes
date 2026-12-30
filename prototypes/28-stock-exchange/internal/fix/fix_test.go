package fix

import (
	"bufio"
	"bytes"
	"errors"
	"testing"
)

func TestRoundTripAndCorruption(t *testing.T) {
	msg := Encode([]Field{{35, "D"}, {55, "ACME"}})
	m, err := Read(bufio.NewReader(bytes.NewReader(append(msg, msg...))))
	if err != nil || m[55] != "ACME" {
		t.Fatal(m, err)
	}
	bad := bytes.Replace(msg, []byte("ACME"), []byte("ACMF"), 1)
	if _, err := Read(bufio.NewReader(bytes.NewReader(bad))); !errors.Is(err, ErrMalformed) {
		t.Fatal(err)
	}
}
