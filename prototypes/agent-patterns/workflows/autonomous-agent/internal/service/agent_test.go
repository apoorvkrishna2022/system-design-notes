package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/autonomous-agent/internal/repository"
)

func workspace(t *testing.T) (*repository.Dir, string) {
	dir := t.TempDir()
	w, err := repository.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.Close() })
	return w, dir
}

func call(name string, args map[string]any) kit.Step { return kit.CallTools(kit.NewCall(name, args)) }

func TestWorkspaceCannotBeEscaped(t *testing.T) {
	w, dir := workspace(t)
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("s"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"link", outside, "../x"} {
		if _, err := w.Read(p); err == nil {
			t.Errorf("read %s", p)
		}
		if err := w.Write(p, "x"); err == nil {
			t.Errorf("wrote %s", p)
		}
	}
}

func TestDeniedDeleteKeepsFile(t *testing.T) {
	w, _ := workspace(t)
	if err := w.Write("keep", "x"); err != nil {
		t.Fatal(err)
	}
	f := kit.NewFake(call("delete_file", map[string]any{"name": "keep"}), kit.Say("ok"))
	a := Agent{Model: f, Work: w, MaxSteps: 2, Check: func(repository.Workspace) error { return nil }}
	if _, err := a.Run(context.Background(), "t"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Read("keep"); err != nil {
		t.Fatal("deleted")
	}
}

func TestStopRules(t *testing.T) {
	w, _ := workspace(t)
	run := func(f *kit.Fake) error {
		_, err := Agent{Model: f, Work: w, MaxSteps: 5, Check: ConfigCheck}.Run(context.Background(), "t")
		return err
	}
	if err := run(kit.NewFake().Default(call("list_files", map[string]any{}))); !errors.Is(err, ErrStuck) {
		t.Fatal(err)
	}
	if err := run(kit.NewFake().Default(kit.Say("done!"))); !errors.Is(err, ErrMaxSteps) {
		t.Fatal("a false claim of success must not end the run", err)
	}
}
