package tinyexpr

import "testing"

func TestEval(t *testing.T) {
	src := "if 3 return 100\nreturn x * x + 2"
	for x, want := range map[int]int{3: 100, 4: 18} {
		if got, err := Eval(src, x); err != nil || got != want {
			t.Error(x, got, err)
		}
	}
	for _, bad := range []string{"", "import os", "return y", "if a return 1"} {
		if _, err := Eval(bad, 1); err == nil {
			t.Error("accepted", bad)
		}
	}
}
