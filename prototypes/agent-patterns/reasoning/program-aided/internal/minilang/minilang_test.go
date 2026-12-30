package minilang

import (
	"strings"
	"testing"
)

func TestPrecedenceListsAndUnary(t *testing.T) {
	got, err := Run("a = 2 + 3 * 4\nb = [a, -(1+1)] # comment\nanswer = sum(b) / 2 + max(1, 2)", Builtins())
	if err != nil || got != 8 {
		t.Fatal(got, err)
	}
}

func TestHostileAndBrokenProgramsFail(t *testing.T) {
	for _, src := range []string{
		"import os", `answer = open("/etc/passwd")`, "answer = 1; answer = 2", "answer = x",
		"answer = 1/0", "answer = (1", "answer = " + strings.Repeat("(", 100) + "1",
		strings.Repeat("a = 1\n", 1000), "x = 1", `answer = "text"`, `answer = "unterminated`,
		"answer = sum()", "answer = 1 2",
	} {
		if v, err := Run(src, Builtins()); err == nil {
			t.Errorf("%.40q ran and returned %v", src, v)
		}
	}
}
