package main

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"sync"
	"testing"

	"prototypes/agent-patterns/control-and-runtime/human-in-the-loop/internal/domain"
	"prototypes/agent-patterns/control-and-runtime/human-in-the-loop/internal/repository"
	"prototypes/agent-patterns/control-and-runtime/human-in-the-loop/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func stores(t *testing.T) map[string]repository.Runs {
	return map[string]repository.Runs{
		"memory": repository.NewMemory(),
		"file":   repository.NewFile(filepath.Join(t.TempDir(), "runs.json")),
	}
}

func TestPauseThenExecuteExactlyOnce(t *testing.T) {
	ctx := context.Background()
	for name, store := range stores(t) {
		book := &ledger{}
		f := kit.NewFake(kit.CallTools(kit.NewCall("refund", refundArgs{"B", 3000})), report)
		a := service.New(f, book.tools(), policy, store)
		out, err := a.Start(ctx, "x", "go")
		if err != nil || out.Waiting == nil || len(book.paid) != 0 {
			t.Fatal(name, out, err)
		}
		if _, err := a.Resume(ctx, "x"); !errors.Is(err, domain.ErrState) {
			t.Fatal(name, "resumed without approval:", err)
		}
		if err := a.Decide("x", domain.Decision{Approve: true}); err != nil {
			t.Fatal(err)
		}
		if err := a.Decide("x", domain.Decision{}); !errors.Is(err, domain.ErrState) {
			t.Fatal(name, "decided twice:", err)
		}
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() { a.Resume(ctx, "x") })
		}
		wg.Wait()
		if len(book.paid) != 1 {
			t.Fatal(name, "paid", book.paid)
		}
	}
}

func TestTamperedArgsAreRefused(t *testing.T) {
	ctx := context.Background()
	store := repository.NewMemory()
	book := &ledger{}
	a := service.New(kit.NewFake(kit.CallTools(kit.NewCall("refund", refundArgs{"B", 3000}))), book.tools(), policy, store)
	if _, err := a.Start(ctx, "x", "go"); err != nil {
		t.Fatal(err)
	}
	if err := a.Decide("x", domain.Decision{Approve: true}); err != nil {
		t.Fatal(err)
	}
	r, _ := store.Get("x")
	r.Call.Args = []byte(`{"order":"B","amount":9999}`)
	if err := store.Save(&r); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Resume(ctx, "x"); !errors.Is(err, domain.ErrTampered) || len(book.paid) != 0 {
		t.Fatal(err, book.paid)
	}
}

func TestPolicyFailsClosed(t *testing.T) {
	if !policy(kit.NewCall("refund", `{"amount":"lots"}`)) || !policy(kit.NewCall("other", `{}`)) {
		t.Fatal("unreadable calls must need approval")
	}
}

func TestDemo(t *testing.T) {
	if err := run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}
