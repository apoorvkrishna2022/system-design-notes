package minilang

import (
	"errors"
	"strings"
	"testing"
)

func run(t *testing.T, src string, args ...int64) (int64, error) {
	t.Helper()
	p, err := Parse(src)
	if err != nil {
		return 0, err
	}
	return p.Call("f", args, 1000)
}

func TestPrecedenceLoopsAndCalls(t *testing.T) {
	src := `
func sq(x) { return x * x }
func f(n) {
  s = 0
  i = 1
  while i <= n { s = s + sq(i); i = i + 1 }
  if s > 10 && n != 0 { return s + 2 * 3 } else { return -s }
}`
	if v, err := run(t, src, 3); err != nil || v != 20 {
		t.Fatalf("got %d, %v", v, err)
	}
}

func TestHostileProgramsAreContained(t *testing.T) {
	cases := map[string]error{
		`func f() { while 1 { x = 1 } return 0 }`: ErrBudget,
		`func f() { return f() }`:                 ErrDepth,
	}
	for src, want := range cases {
		if _, err := run(t, src); !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", src, err, want)
		}
	}
	deep := "func f() { return " + strings.Repeat("(", 1000) + "1" + strings.Repeat(")", 1000) + " }"
	for _, bad := range []string{deep, strings.Repeat("x", MaxSource+1), "func f() { return $ }", "func f() {", "func f() { return 1/0 }"} {
		if _, err := run(t, bad); err == nil {
			t.Errorf("accepted hostile input %.40q", bad)
		}
	}
}
