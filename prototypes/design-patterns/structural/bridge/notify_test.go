package main

import (
	"strings"
	"testing"
)

func TestDigestFitsEveryChannel(t *testing.T) {
	d := Digest{Items: []string{strings.Repeat("é", 200)}}
	for _, max := range []int{0, 60, 80} {
		c := NewOutbox("c", max)
		if err := d.Send(c, "u"); err != nil {
			t.Fatalf("limit %d: %v", max, err)
		}
	}
}

func TestOTPNeverTruncated(t *testing.T) {
	c := NewOutbox("tiny", 10)
	if err := (OTP{Code: "123456"}).Send(c, "u"); err == nil || len(c.Sent) != 0 {
		t.Fatalf("want rejection, got err=%v sent=%v", err, c.Sent)
	}
}

func TestAlertFallback(t *testing.T) {
	primary, backup := NewOutbox("sms", 60), NewOutbox("email", 0)
	primary.SetDown(true)
	if err := (Alert{Service: "s", Detail: "d", Fallback: backup}).Send(primary, "u"); err != nil {
		t.Fatal(err)
	}
	if len(backup.Sent) != 1 {
		t.Fatalf("backup got %d", len(backup.Sent))
	}
	if err := (Alert{Service: "s", Detail: "d"}).Send(primary, "u"); err == nil {
		t.Fatal("no fallback: want error")
	}
}
