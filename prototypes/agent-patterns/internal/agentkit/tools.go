package agentkit

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// ToolDef is what the model is told about a tool.
type ToolDef struct {
	Name        string
	Description string
	Schema      Schema // of the arguments; use Object(...)
}

// Tool pairs a definition with the code that runs it. Run receives arguments
// that already passed the schema; it must still check meaning (ranges, paths,
// permissions) because the model is not trusted.
type Tool struct {
	ToolDef
	Run func(ctx context.Context, args json.RawMessage) (string, error)
}

// maxResult bounds one tool result so that it cannot flood the context window.
const maxResult = 16 << 10

// Registry is the allow-list of tools: a model can only run what is in it.
// Safe for concurrent use.
type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
	order []string
}

// NewRegistry builds a registry and panics on a programming error such as a
// duplicate name.
func NewRegistry(tools ...Tool) *Registry {
	r := &Registry{tools: map[string]Tool{}}
	for _, t := range tools {
		if err := r.Register(t); err != nil {
			panic(err)
		}
	}
	return r
}

// Register adds a tool.
func (r *Registry) Register(t Tool) error {
	switch {
	case t.Name == "" || t.Run == nil:
		return fmt.Errorf("tool %q needs a name and a Run func", t.Name)
	case t.Schema.Type != "object":
		return fmt.Errorf("tool %q: schema must be an object", t.Name)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, dup := r.tools[t.Name]; dup {
		return fmt.Errorf("tool %q registered twice", t.Name)
	}
	r.tools[t.Name] = t
	r.order = append(r.order, t.Name)
	return nil
}

// Defs lists the definitions in registration order (a stable order keeps the
// prompt prefix, and so the cache, unchanged).
func (r *Registry) Defs() []ToolDef {
	r.mu.RLock()
	defer r.mu.RUnlock()
	defs := make([]ToolDef, 0, len(r.order))
	for _, n := range r.order {
		defs = append(defs, r.tools[n].ToolDef)
	}
	return defs
}

// Subset returns a registry with only the named tools, to give a sub-agent the
// least privilege it needs. Unknown names are ignored.
func (r *Registry) Subset(names ...string) *Registry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sub := NewRegistry()
	for _, n := range r.order {
		if slices.Contains(names, n) {
			sub.tools[n] = r.tools[n]
			sub.order = append(sub.order, n)
		}
	}
	return sub
}

// Execute validates and runs one call. It never fails the program: every
// problem becomes an error result that the model can read and correct.
func (r *Registry) Execute(ctx context.Context, call ToolCall) (res ToolResult) {
	res.CallID = call.ID
	fail := func(format string, a ...any) ToolResult {
		return ToolResult{CallID: call.ID, Content: clip(fmt.Sprintf(format, a...)), IsError: true}
	}
	r.mu.RLock()
	t, ok := r.tools[call.Name]
	known := strings.Join(r.order, ", ")
	r.mu.RUnlock()
	if !ok {
		return fail("unknown tool %q; available: %s", call.Name, known)
	}
	if err := t.Schema.Validate(call.Args); err != nil {
		return fail("invalid arguments for %s: %v", call.Name, err)
	}
	if err := ctx.Err(); err != nil {
		return fail("not run: %v", err)
	}
	defer func() {
		if p := recover(); p != nil {
			res = fail("tool %s crashed: %v", call.Name, p)
		}
	}()
	out, err := t.Run(ctx, call.Args)
	if err != nil {
		return fail("%v", err)
	}
	if out == "" {
		out = "(no output)"
	}
	res.Content = clip(out)
	return res
}

// ExecuteAll runs calls one after another and keeps their order.
func (r *Registry) ExecuteAll(ctx context.Context, calls []ToolCall) []ToolResult {
	out := make([]ToolResult, len(calls))
	for i, c := range calls {
		out[i] = r.Execute(ctx, c)
	}
	return out
}

func clip(s string) string {
	if len(s) <= maxResult {
		return s
	}
	n := maxResult
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "\n[truncated]"
}
