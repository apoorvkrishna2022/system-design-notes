package main

import (
	"errors"
	"strings"
	"testing"
)

func TestValuesAreNeverInlined(t *testing.T) {
	q, err := From("t").Where("a", "=", "x' OR 1=1").Where("b", ">", 2).Limit(1).Build()
	if err != nil || q.SQL != "SELECT * FROM t WHERE a = $1 AND b > $2 LIMIT 1" || len(q.Args) != 2 {
		t.Fatalf("%+v %v", q, err)
	}
}

func TestBranchesDoNotShareState(t *testing.T) {
	// Three conditions leave spare slice capacity, the case where aliasing bites.
	base := From("t").Where("a", "=", 1).Where("b", "=", 2).Where("c", "=", 3).Limit(1)
	x, y := base.Where("x", "=", 1), base.Where("y", "=", 1)
	qx, _ := x.Build()
	qy, _ := y.Build()
	if !strings.Contains(qx.SQL, "x = $4") || !strings.Contains(qy.SQL, "y = $4") {
		t.Fatal(qx.SQL, qy.SQL)
	}
}

func TestInvalid(t *testing.T) {
	for _, b := range []Builder{From("t"), From("t;--").Limit(1), From("t").Where("a", "OR", 1).Limit(1)} {
		if _, err := b.Build(); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%+v: %v", b, err)
		}
	}
}
