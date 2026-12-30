package smtp

import (
	"testing"
)

type sink struct{ got []byte }

func (s *sink) CheckRecipient(a string) error {
	if a != "ok@x.test" {
		return &Error{550, "no such user"}
	}
	return nil
}
func (s *sink) Accept(_ []string, raw []byte) error { s.got = raw; return nil }

func TestDotStuffingAndRejection(t *testing.T) {
	in := &sink{}
	srv, err := Listen("127.0.0.1:0", in)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	raw := "h: 1\r\n\r\n.\r\n..two\r\nend"
	rejected, err := (&Client{}).Send(srv.Addr(), "a@y.test", []string{"ok@x.test", "no@x.test"}, []byte(raw))
	if err != nil || string(in.got) != raw {
		t.Fatalf("%v %q", err, in.got)
	}
	if !Permanent(rejected["no@x.test"]) || len(rejected) != 1 {
		t.Fatal(rejected)
	}
}
