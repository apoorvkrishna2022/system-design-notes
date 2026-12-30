package presign

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestRejectsTamperingAndExpiry(t *testing.T) {
	now := time.Unix(1000, 0)
	s := Signer{[]byte("k"), func() time.Time { return now }}
	path, query, _ := strings.Cut(s.Sign("PUT", "/upload/v1", 100, time.Minute), "?")
	q, _ := url.ParseQuery(query)
	if err := s.Verify("PUT", path, q); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"GET", path}, {"PUT", "/upload/v2"}} {
		if err := s.Verify(c[0], c[1], q); err != ErrSignature {
			t.Fatalf("%v accepted: %v", c, err)
		}
	}
	now = now.Add(2 * time.Minute)
	if err := s.Verify("PUT", path, q); err != ErrExpired {
		t.Fatal("expired URL accepted", err)
	}
}
