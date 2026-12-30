// Command mcp-stdio is an MCP-style tool server and client over stdio. The
// demo starts this same binary as the server subprocess.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// conn is a running server as the client sees it.
type conn struct {
	in    io.WriteCloser
	out   io.Reader
	close func() error
}

type spawner func(ctx context.Context, legacy bool) (conn, error)

// spawnSelf starts this program in server mode and talks over its pipes.
func spawnSelf(ctx context.Context, legacy bool) (conn, error) {
	exe, err := os.Executable()
	if err != nil {
		return conn{}, err
	}
	mode := "-server"
	if legacy {
		mode = "-legacy-server"
	}
	cmd := exec.CommandContext(ctx, exe, mode)
	in, err := cmd.StdinPipe()
	if err != nil {
		return conn{}, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return conn{}, err
	}
	if err := cmd.Start(); err != nil {
		return conn{}, err
	}
	return conn{in, out, func() error {
		// Shutdown order: close stdin, wait, and only then kill our child.
		in.Close()
		timer := time.AfterFunc(2*time.Second, func() { cmd.Process.Kill() })
		defer timer.Stop()
		return cmd.Wait()
	}}, nil
}

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	asServer := flag.Bool("server", false, "run as an MCP server on stdin/stdout")
	asLegacy := flag.Bool("legacy-server", false, "run as a pre-2026 server (initialize handshake)")
	flag.Parse()
	ctx := context.Background()
	var err error
	if *asServer || *asLegacy {
		s := &server{tools: noteTools(), legacyOnly: *asLegacy}
		err = s.serve(ctx, os.Stdin, os.Stdout, io.Discard)
	} else {
		err = run(ctx, os.Stdout, opts, spawnSelf)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func lastResult(prefix string) kit.Step {
	return func(req kit.Request) (*kit.Response, error) {
		r := req.Messages[len(req.Messages)-1].ToolResults
		return kit.Say(prefix + r[len(r)-1].Content)(req)
	}
}

func agentLoop(ctx context.Context, model kit.Model, reg *kit.Registry, task string) (string, error) {
	history := []kit.Message{kit.User(task)}
	for {
		resp, err := model.Complete(ctx, kit.Request{Messages: history, Tools: reg.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return "", err
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			return resp.Message.Text, nil
		}
		history = append(history, kit.Results(reg.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
}

func run(ctx context.Context, w io.Writer, opts *kit.Options, spawn spawner) error {
	fmt.Fprintln(w, opts.Banner())
	trace := kit.NewTrace(w)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	for _, legacy := range []bool{false, true} {
		trace.Section("legacy server: %v", legacy)
		srv, err := spawn(ctx, legacy)
		if err != nil {
			return err
		}
		err = func() error {
			c := newClient(srv.out, srv.in)
			version, err := c.connect(ctx)
			if err != nil {
				return err
			}
			reg, offered, err := c.registry(ctx, "add_note", "search_notes")
			if err != nil {
				return err
			}
			fmt.Fprintf(w, "speaking %s; server offers %v; host exposes %d of them\n", version, offered, len(reg.Defs()))

			model, err := opts.Select(kit.NewFake(
				kit.CallTools(kit.NewCall("add_note", map[string]any{"text": "Renew passport in March"})),
				kit.CallTools(kit.NewCall("search_notes", map[string]any{"text": ""})), // tool error
				kit.CallTools(kit.NewCall("delete_all_notes", map[string]any{})),       // not exposed
				kit.CallTools(kit.NewCall("search_notes", map[string]any{"text": "passport"})),
				lastResult("From the notes server: "),
			))
			if err != nil {
				return err
			}
			budget := kit.NewBudget(kit.Limits{MaxCalls: 8})
			answer, err := agentLoop(ctx, kit.Traced(kit.Limit(model, budget), trace), reg, "Note that I must renew my passport, then check it is there.")
			if err != nil {
				return err
			}
			fmt.Fprintln(w, "answer:", answer)

			var res callResult
			err = c.call(ctx, "tools/call", map[string]any{"name": "nope"}, &res)
			var re *rpcError
			if errors.As(err, &re) {
				fmt.Fprintf(w, "protocol error for an unknown tool: %d %s\n", re.Code, re.Message)
			}
			return nil
		}()
		if cerr := srv.close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	return nil
}
