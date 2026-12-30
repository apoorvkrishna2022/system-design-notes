// Command progressive-loading loads skills and tools only when asked for.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"prototypes/agent-patterns/control-and-runtime/progressive-loading/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// catalog stands for a large tool library, e.g. several connected servers.
func catalog() []kit.Tool {
	var tools []kit.Tool
	for _, area := range []string{"calendar", "invoice", "ticket", "warehouse", "payroll"} {
		for _, verb := range []string{"create", "get", "update", "delete", "list", "export"} {
			name := verb + "_" + area
			tools = append(tools, kit.Tool{
				ToolDef: kit.ToolDef{Name: name,
					Description: fmt.Sprintf("Use to %s a %s record in the company system.", verb, area),
					Schema:      kit.Object(map[string]kit.Schema{"id": kit.String("record id")}, "id")},
				Run: func(_ context.Context, raw json.RawMessage) (string, error) {
					var in struct{ ID string }
					if err := json.Unmarshal(raw, &in); err != nil {
						return "", err
					}
					return name + " done for " + in.ID, nil
				},
			})
		}
	}
	return tools
}

// writeSkills creates the demo skill folder.
func writeSkills(dir string) error {
	files := map[string]string{
		"refunds/SKILL.md": "---\ndescription: How to refund a customer.\n---\n" +
			"1. Get the invoice.\n2. Check the limit in limits.txt before refunding.\n",
		"refunds/limits.txt": "Refunds above 500 rupees need a manager.\n",
		"onboarding/SKILL.md": "---\ndescription: How to set up a new employee.\n---\n" +
			strings.Repeat("Long onboarding checklist step.\n", 100),
	}
	for name, text := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func script() *kit.Fake {
	c := func(name string, args map[string]any) kit.Step { return kit.CallTools(kit.NewCall(name, args)) }
	return kit.NewFake(
		c("load_skill", map[string]any{"name": "refunds"}),
		c("read_skill_file", map[string]any{"name": "refunds", "path": "../../secrets.txt"}), // escape attempt
		c("read_skill_file", map[string]any{"name": "refunds", "path": "limits.txt"}),
		c("get_invoice", map[string]any{"id": "INV-7"}), // not enabled yet
		c("search_tools", map[string]any{"query": "frobnicate money"}),
		c("search_tools", map[string]any{"query": "get invoice"}),
		c("get_invoice", map[string]any{"id": "INV-7"}),
		kit.Say("Checked the invoice and the refund limit."),
	)
}

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// promptBytes is the fixed text a request carries before any conversation.
func promptBytes(system string, defs []kit.ToolDef) (int, error) {
	b, err := json.Marshal(defs)
	return len(system) + len(b), err
}

func run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	trace := kit.NewTrace(w)
	dir, err := os.MkdirTemp("", "skills-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := writeSkills(dir); err != nil {
		return err
	}
	skills, err := repository.OpenDir(dir)
	if err != nil {
		return err
	}
	defer skills.Close()

	// Eager: every definition and every skill body in every request.
	all := catalog()
	var defs []kit.ToolDef
	for _, t := range all {
		defs = append(defs, t.ToolDef)
	}
	metas, err := skills.List()
	if err != nil {
		return err
	}
	var everything strings.Builder
	for _, m := range metas {
		body, err := skills.Body(m.Name)
		if err != nil {
			return err
		}
		everything.WriteString(body)
	}
	eager, err := promptBytes(everything.String(), defs)
	if err != nil {
		return err
	}

	fake := script()
	model, err := opts.Select(fake)
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 12})
	s := newSession(skills, all)
	trace.Section("progressive: start with 3 tools and skill descriptions")
	answer, err := s.run(ctx, kit.Traced(kit.Limit(model, budget), trace), skills, "Can I refund invoice INV-7?")
	if err != nil {
		fmt.Fprintln(w, "stopped:", err)
	}
	fmt.Fprintln(w, "answer:", answer)
	fmt.Fprintln(w, "spent: ", budget)

	trace.Section("fixed prompt bytes per request")
	fmt.Fprintf(w, "eager (all %d tools + all skill bodies): %d\n", len(all), eager)
	for i, req := range fake.Calls() { // empty with -live
		n, err := promptBytes(req.System, req.Tools)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "progressive request %d: %d tools, %d bytes (+ whatever was loaded into history)\n", i+1, len(req.Tools), n)
	}
	return nil
}
