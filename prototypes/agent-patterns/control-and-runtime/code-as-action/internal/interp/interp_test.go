package interp

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	out, err := Run(context.Background(), `x = 2 + 3 * 4 if x > 13 { print("y", x) }`, nil, 100)
	if err != nil || out != "y 14\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestLimits(t *testing.T) {
	for _, src := range []string{
		`while 1 == 1 { x = 1 }`,
		`s = "a" while 1 == 1 { s = s + s }`,
		`while 1 == 1 { print("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa") }`,
	} {
		if _, err := Run(context.Background(), src, nil, 100_000); !errors.Is(err, ErrLimit) {
			t.Errorf("%s: %v", src, err)
		}
	}
}

func TestBadPrograms(t *testing.T) {
	for _, src := range []string{
		`exec("x")`, `x = `, `"open`, `x = ;`, `for in x {}`, `if 1 {`, `print(y)`,
		strings.Repeat("(", 2000), "x = 1" + strings.Repeat("+1", 1000), strings.Repeat("if 1 == 1 {", 300),
	} {
		if _, err := Run(context.Background(), src, nil, 100); err == nil {
			t.Errorf("accepted %.40q", src)
		}
	}
}
