package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func repo(t *testing.T) fileRepo {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return fileRepo{root}
}

func TestResumeAcrossHarnesses(t *testing.T) {
	r, ctx, fake := repo(t), context.Background(), script()
	h := &Harness{Model: fake, Repo: r}
	if err := h.Initialize(ctx, goal); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Session(ctx, 1); err != nil {
		t.Fatal(err)
	}
	// A brand new harness, as after a restart, carries on from the files.
	h = &Harness{Model: fake, Repo: r}
	if err := h.Initialize(ctx, goal); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions(ctx, h); err != nil {
		t.Fatal(err)
	}
	log, _ := r.Log()
	for _, want := range []string{"usage FAIL", "session crashed", "faq PASS"} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
}

func TestRegressionIsReopened(t *testing.T) {
	r := repo(t)
	r.SaveFeatures([]Feature{{ID: "a", File: "a.md", Needs: "x", Passes: true}})
	h := &Harness{Model: kit.NewFake(write("a.md", "x"), kit.Say("fixed")), Repo: r}
	done, err := h.Session(context.Background(), 1)
	f, _ := r.Features()
	if done || err != nil || !f[0].Passes {
		t.Fatal(done, err, f)
	}
}

func TestWriteIsConfined(t *testing.T) {
	r := repo(t)
	for _, name := range []string{"../x.md", "/etc/x.md", "features.json", "progress.txt", "run.sh"} {
		if r.Write(name, "x") == nil {
			t.Errorf("wrote %s", name)
		}
	}
}

// Each session finishes one feature, so the largest accepted list needs as
// many sessions as there are features. That must count as finished.
func TestFullFeatureListFinishes(t *testing.T) {
	var features []Feature
	fake := kit.NewFake()
	for i := range maxFeatures {
		name := fmt.Sprintf("f%d.md", i)
		features = append(features, Feature{ID: name, Want: name, File: name, Needs: "ok"})
		fake.On("coder", write(name, "ok"), kit.Say("done"))
	}
	b, err := json.Marshal(features)
	if err != nil {
		t.Fatal(err)
	}
	r := repo(t)
	if err := r.replace(featureFile, b); err != nil {
		t.Fatal(err)
	}
	n, err := sessions(context.Background(), &Harness{Model: fake, Repo: r})
	if err != nil || n != maxFeatures {
		t.Fatalf("sessions = %d, %v", n, err)
	}
}
