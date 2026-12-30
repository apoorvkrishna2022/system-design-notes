package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"prototypes/agent-patterns/control-and-runtime/progressive-loading/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func open(t *testing.T) (*repository.Dir, string) {
	dir := filepath.Join(t.TempDir(), "skills")
	if err := writeSkills(dir); err != nil {
		t.Fatal(err)
	}
	d, err := repository.OpenDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d, dir
}

func TestNoEscape(t *testing.T) {
	d, dir := open(t)
	secret := filepath.Join(filepath.Dir(dir), "secret")
	if err := os.WriteFile(secret, []byte("s"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(dir, "refunds", "link")); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"refunds", "../../secret"}, {"refunds", secret}, {"refunds", "link"}, {"..", "secret"}, {"refunds", "../onboarding/SKILL.md"}} {
		if _, err := d.File(c[0], c[1]); err == nil {
			t.Error("read", c)
		}
	}
}

func TestToolsAppearOnlyAfterSearch(t *testing.T) {
	d, _ := open(t)
	f := script()
	if _, err := newSession(d, catalog()).run(context.Background(), f, d, "x"); err != nil {
		t.Fatal(err)
	}
	calls := f.Calls()
	if len(calls[0].Tools) != 3 || len(calls[len(calls)-1].Tools) <= 3 {
		t.Fatal(len(calls[0].Tools), len(calls[len(calls)-1].Tools))
	}
	early := calls[4].Messages
	if r := early[len(early)-1].ToolResults[0]; !r.IsError {
		t.Fatal("unloaded tool ran")
	}
}

func TestDemo(t *testing.T) {
	if err := run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}
