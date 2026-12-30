package main

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestPolicies(t *testing.T) {
	s, err := compare(context.Background(), &kit.Options{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	strong, parseOnly, casc, routed := s[0], s[1], s[2], s[3]
	if strong.correct != 4 || parseOnly.correct != 2 || casc.correct != 3 || routed.correct != 4 {
		t.Fatal(s)
	}
	if !(routed.meter.Cost < strong.meter.Cost && casc.meter.Cost < strong.meter.Cost) {
		t.Fatal(s)
	}
}

func TestBreaker(t *testing.T) {
	now := time.Unix(0, 0)
	b := &Breaker{Threshold: 2, Cooldown: time.Second, Now: func() time.Time { return now }}
	b.Report(false)
	b.Report(false)
	if b.Allow() {
		t.Fatal("should be open")
	}
	now = now.Add(time.Second)
	if !b.Allow() || b.Allow() {
		t.Fatal("exactly one probe")
	}
	b.Report(true)
	if !b.Allow() {
		t.Fatal("should close")
	}
}

func TestVerify(t *testing.T) {
	doc := "subtotal 100 tax 18 total 118"
	for _, bad := range []string{"", `{"subtotal":1,"tax":1,"total":3}`, `{"subtotal":50,"tax":68,"total":118}`} {
		if _, err := verify(doc, bad); err == nil {
			t.Error("accepted", bad)
		}
	}
}

func TestDemo(t *testing.T) {
	if err := run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}

func TestOpenBreakerStopsCalls(t *testing.T) {
	down := kit.NewFake().Default(kit.Fail(errors.New("down")))
	tier := &Tier{Name: "t", Model: down, Breaker: &Breaker{Threshold: 1, Cooldown: time.Hour, Now: time.Now}}
	var meter Meter
	for range 3 {
		cascade(context.Background(), []*Tier{tier}, &meter, nil, "", verify)
	}
	if len(down.Calls()) != 1 || meter.Calls != 1 {
		t.Fatal(len(down.Calls()), meter.Calls)
	}
}
