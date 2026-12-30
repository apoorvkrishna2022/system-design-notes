package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"prototypes/agent-patterns/control-and-runtime/durable-execution/internal/domain"
	"prototypes/agent-patterns/control-and-runtime/durable-execution/internal/repository"
	"prototypes/agent-patterns/control-and-runtime/durable-execution/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestCrashResumeChargesOnce(t *testing.T) {
	ctx := context.Background()
	j := repository.File{Path: filepath.Join(t.TempDir(), "j")}
	pay := &gateway{seen: map[string]string{}}
	f := script()

	r, _ := service.Open("w", j)
	r.CrashAfterEffect = "charge"
	if _, err := refundFlow(ctx, r, f, pay, "c"); !errors.Is(err, domain.ErrCrash) {
		t.Fatal(err)
	}
	r, _ = service.Open("w", j)
	first, err := refundFlow(ctx, r, f, pay, "c")
	if err != nil || pay.charges != 1 || pay.requests != 2 || r.Replayed != 1 {
		t.Fatal(err, pay, r.Replayed)
	}
	r, _ = service.Open("w", j)
	again, err := refundFlow(ctx, r, f, pay, "c")
	if err != nil || again != first || r.Executed != 0 || len(f.Calls()) != 2 {
		t.Fatal(err, again, r.Executed, len(f.Calls()))
	}
	r, _ = service.Open("w", j)
	if _, err := refundFlow(ctx, r, f, pay, "other"); !errors.Is(err, domain.ErrNondeterminism) {
		t.Fatal(err)
	}
}

func TestTornWriteIsDropped(t *testing.T) {
	j := repository.File{Path: filepath.Join(t.TempDir(), "j")}
	if err := j.Append(domain.Event{Name: "a", Result: []byte(`1`)}); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(j.Path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"seq":1,"na`)
	f.Close()
	for _, want := range []int{1, 2} {
		events, err := j.Load()
		if err != nil || len(events) != want {
			t.Fatal(events, err)
		}
		if err := j.Append(domain.Event{Seq: 1, Name: "b", Result: []byte(`2`)}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDemo(t *testing.T) {
	if err := run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}
