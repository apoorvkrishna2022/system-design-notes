package transport

import "testing"

func TestTokenCannotBeForged(t *testing.T) {
	tk := Tokens{Key: []byte("k")}
	good := tk.Issue("ann")
	if u, ok := tk.Verify(good); !ok || u != "ann" {
		t.Fatal("valid token rejected")
	}
	for _, bad := range []string{"bob" + good[3:], "ann", "", Tokens{Key: []byte("x")}.Issue("ann")} {
		if _, ok := tk.Verify(bad); ok {
			t.Fatal("accepted", bad)
		}
	}
}
