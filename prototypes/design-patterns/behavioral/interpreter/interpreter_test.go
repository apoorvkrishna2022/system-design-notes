package main

import (
	"strings"
	"testing"
)

func TestEval(t *testing.T) {
	ctx := Context{"a": 5, "s": "x"}
	for rule, want := range map[string]bool{
		"a == 5":                        true,
		"a >= 6":                        false,
		"not a < 3":                     true,
		"s == 'x' or a > 9 and a < 1":   true,  // "and" binds tighter
		"(s == 'x' or a > 9) and a < 1": false, // parentheses win
		"a > 9 and missing == 1":        false, // short circuit
	} {
		e, err := Parse(rule)
		if err != nil {
			t.Fatalf("%s: %v", rule, err)
		}
		if got, err := e.Eval(ctx); err != nil || got != want {
			t.Errorf("%s = %v %v, want %v", rule, got, err, want)
		}
	}
}

func TestErrors(t *testing.T) {
	for _, bad := range []string{"", "a", "a =! 1", "a == ", "a == 'x", "a == 1 b", "1 == a", "a # 1",
		strings.Repeat("not ", 1000) + "a == 1"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) should fail", bad)
		}
	}
	e, _ := Parse("not a == 'str'")
	if v, err := e.Eval(Context{"a": 1}); err == nil || v {
		t.Fatal("type mismatch must error and be false", v, err)
	}
}
