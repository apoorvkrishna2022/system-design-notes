package signature

import (
	"testing"
	"time"
)

func TestVerify(t *testing.T) {
	secret, body := []byte("s"), []byte("{}")
	h := Sign(secret, body, time.Hour)
	if err := Verify(secret, body, h, time.Hour+time.Minute); err != nil {
		t.Fatal(err)
	}
	for name, err := range map[string]error{
		"tampered": Verify(secret, []byte("{ }"), h, time.Hour),
		"secret":   Verify([]byte("t"), body, h, time.Hour),
		"old":      Verify(secret, body, h, 2*time.Hour),
		"garbage":  Verify(secret, body, "nope", time.Hour),
	} {
		if err == nil {
			t.Error(name, "accepted")
		}
	}
}
