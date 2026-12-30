// Command code-as-action compares one-tool-call-per-turn with a model that
// writes a small program.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"prototypes/agent-patterns/control-and-runtime/code-as-action/internal/interp"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const task = "What is the total of all overdue invoices?"

type invoice struct {
	amount  int
	overdue bool
}

var ids = []any{"inv-1", "inv-2", "inv-3", "inv-4", "inv-5"}

var books = map[string]invoice{
	"inv-1": {1200, true}, "inv-2": {800, false}, "inv-3": {450, true}, "inv-4": {3000, false}, "inv-5": {99, true},
}

// hostFuncs is everything model-written code can reach.
func hostFuncs() map[string]interp.Func {
	return map[string]interp.Func{
		"list_invoices": func(context.Context, []any) (any, error) { return ids, nil },
		"get_invoice": func(_ context.Context, args []any) (any, error) {
			if len(args) != 1 {
				return nil, errors.New("want one id")
			}
			id, _ := args[0].(string)
			inv, ok := books[id]
			if !ok {
				return nil, fmt.Errorf("no invoice %q", id)
			}
			return map[string]any{"amount": inv.amount, "overdue": inv.overdue}, nil
		},
	}
}

// codeAgent gives the model one "tool": run a program.
func codeAgent(ctx context.Context, model kit.Model) (string, error) {
	history := []kit.Message{kit.User(task)}
	for range 4 {
		resp, err := model.Complete(ctx, kit.Request{
			System:   "Reply with a program only, then answer from its output. Functions: list_invoices(), get_invoice(id) with fields amount, overdue; print(x). Syntax: x = e, for v in list {..}, if c {..}, while c {..}. Start programs with #code on its own line.",
			Messages: history,
		})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return "", err
		}
		history = append(history, resp.Message)
		src, isCode := strings.CutPrefix(resp.Message.Text, "#code\n")
		if !isCode {
			return resp.Message.Text, nil
		}
		out, err := interp.Run(ctx, src, hostFuncs(), 500)
		observation := "output: " + out
		if err != nil {
			observation += "error: " + err.Error()
		}
		history = append(history, kit.User(observation))
	}
	return "", kit.ErrBudget
}

// jsonAgent does the same job with ordinary tool calls.
func jsonAgent(ctx context.Context, model kit.Model) (string, error) {
	reg := kit.NewRegistry(kit.Tool{
		ToolDef: kit.ToolDef{Name: "get_invoice", Description: "One invoice: inv-1 to inv-5.",
			Schema: kit.Object(map[string]kit.Schema{"id": kit.String("invoice id")}, "id")},
		Run: func(ctx context.Context, args json.RawMessage) (string, error) {
			var in struct{ ID string }
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			v, err := hostFuncs()["get_invoice"](ctx, []any{in.ID})
			if err != nil {
				return "", err
			}
			b, err := json.Marshal(v)
			return string(b), err
		},
	})
	history := []kit.Message{kit.User(task)}
	for range 8 {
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
	return "", kit.ErrBudget
}

// sumResults is the fake doing in its "head" what the program does in code: it
// adds up the tool results actually present in the history.
func sumResults(req kit.Request) (*kit.Response, error) {
	total := 0
	for _, m := range req.Messages {
		for _, r := range m.ToolResults {
			var inv struct {
				Amount  int
				Overdue bool
			}
			if json.Unmarshal([]byte(r.Content), &inv) == nil && inv.Overdue {
				total += inv.Amount
			}
		}
	}
	return kit.Say(fmt.Sprintf("Overdue total: %d", total))(req)
}

const goodProgram = `#code
total = 0
for id in list_invoices() {
  inv = get_invoice(id)
  if inv.overdue { total = total + inv.amount }
}
print(total)`

func quoteOutput(req kit.Request) (*kit.Response, error) {
	return kit.Say("Overdue total, from " + req.Messages[len(req.Messages)-1].Text)(req)
}

func jsonScript() *kit.Fake {
	var steps []kit.Step
	for _, id := range ids {
		steps = append(steps, kit.CallTools(kit.NewCall("get_invoice", map[string]any{"id": id})))
	}
	return kit.NewFake(append(steps, sumResults)...)
}

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	trace := kit.NewTrace(w)
	code := func(steps ...kit.Step) *kit.Fake { return kit.NewFake(steps...) }
	for _, s := range []struct {
		title string
		fake  *kit.Fake
		json  bool
	}{
		{"A. JSON tool calls: one round trip per step", jsonScript(), true},
		{"B. code as action: the loop runs outside the model", code(kit.Say(goodProgram), quoteOutput), false},
		{"runtime error is fed back and fixed", code(kit.Say("#code\nprint(get_invoice(\"inv-9\"))"), kit.Say(goodProgram), quoteOutput), false},
		{"hostile or runaway code is contained", code(
			kit.Say("#code\nexec(\"rm -rf /\")"),
			kit.Say("#code\nwhile 1 == 1 { x = 1 }"),
			kit.Say("#code\ns = \"ab\"\nwhile 1 == 1 { s = s + s }"),
			kit.Say("I give up.")), false},
	} {
		model, err := opts.Select(s.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 8})
		model = kit.Traced(kit.Limit(model, budget), trace)
		trace.Section("%s", s.title)
		var answer string
		if s.json {
			answer, err = jsonAgent(ctx, model)
		} else {
			answer, err = codeAgent(ctx, model)
		}
		if err != nil {
			fmt.Fprintln(w, "stopped:", err)
		}
		fmt.Fprintln(w, "answer:", answer)
		fmt.Fprintln(w, "spent: ", budget)
	}
	return nil
}
