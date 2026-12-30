package main

import (
	"context"
	"testing"
	"time"
)

func TestPolicies(t *testing.T) {
	up, down := fake("u", 0, false), fake("d", 0, true)
	cases := []struct {
		policy   Policy
		children []Check
		want     Status
	}{
		{All, []Check{up, down}, Down},
		{Any, []Check{up, down}, Degraded},
		{Any, []Check{down, down}, Down},
		{Any, []Check{up, up}, Up},
		{Optional, []Check{down}, Degraded},
		{All, nil, Up},
		{All, []Check{Group{Policy: All, Children: []Check{Group{Policy: Optional, Children: []Check{down}}}}}, Degraded},
	}
	for i, c := range cases {
		if got := (Group{Policy: c.policy, Children: c.children}).Run(context.Background()).Status; got != c.want {
			t.Errorf("case %d: got %v want %v", i, got, c.want)
		}
	}
}

func TestDeadlineBoundsHungProbe(t *testing.T) {
	block := make(chan struct{})
	defer close(block)
	hung := Probe{Name: "h", Ping: func(context.Context) error { <-block; return nil }} // ignores ctx
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if got := hung.Run(ctx).Status; got != Down {
		t.Fatalf("got %v", got)
	}
}
