package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// TestMain lets the test binary act as the server subprocess.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && (os.Args[1] == "-server" || os.Args[1] == "-legacy-server") {
		s := &server{tools: noteTools(), legacyOnly: os.Args[1] == "-legacy-server"}
		if err := s.serve(context.Background(), os.Stdin, os.Stdout, io.Discard); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestDemoOverRealSubprocess(t *testing.T) {
	var b strings.Builder
	if err := run(context.Background(), &b, &kit.Options{}, spawnSelf); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"speaking " + modernVersion, "speaking " + legacyVersion, "1 match(es)", "Unknown tool: nope"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestProtocolErrors(t *testing.T) {
	in := strings.Join([]string{
		`not json`,
		`{"jsonrpc":"2.0","method":"notifications/x"}`,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{"_meta":{"` + keyVersion + `":"1999-01-01"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"x/y","params":{"_meta":{"` + keyVersion + `":"` + modernVersion + `"}}}`,
	}, "\n") + "\n"
	var out strings.Builder
	s := &server{tools: noteTools()}
	if err := s.serve(context.Background(), strings.NewReader(in), &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var codes []int
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m message
		if err := json.Unmarshal([]byte(line), &m); err != nil || m.Error == nil {
			t.Fatal(line, err)
		}
		codes = append(codes, m.Error.Code)
	}
	want := []int{codeParse, codeInvalidParams, codeUnsupportedVers, codeMethodNotFound}
	if len(codes) != len(want) {
		t.Fatal(codes)
	}
	for i := range want {
		if codes[i] != want[i] {
			t.Fatal(codes)
		}
	}
}

func TestClientSkipsJunkAndTimesOut(t *testing.T) {
	serverOut, w := io.Pipe()
	c := newClient(serverOut, io.Discard)
	go io.WriteString(w, "DEBUG: started\n"+`{"jsonrpc":"2.0","id":1,"result":{"ok":true}}`+"\n")
	var out struct{ OK bool }
	if err := c.call(context.Background(), "x", nil, &out); err != nil || !out.OK || c.junk.Load() != 1 {
		t.Fatal(err, out, c.junk.Load())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := c.call(ctx, "x", nil, &out); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	w.Close()
}
