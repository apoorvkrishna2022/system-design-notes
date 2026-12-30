package expr

import (
	"strings"
	"testing"
)

func TestEval(t *testing.T) {
	v := map[string]int64{"n": 4}
	for src, want := range map[string]int64{"n*(n+1)/2": 10, "2+3*4": 14, "-n % 3": -1, "10-2-3": 5} {
		if got, err := Eval(src, v); err != nil || got != want {
			t.Errorf("%s = %d, %v; want %d", src, got, err, want)
		}
	}
	for _, bad := range []string{"", "1/0", "1%0", "x", "os.Exit(1)", "(1", "1 2", "2147483647*2147483647",
		"99999999999999999999", strings.Repeat("(", 100), strings.Repeat("1+", 200)} {
		if _, err := Eval(bad, v); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
