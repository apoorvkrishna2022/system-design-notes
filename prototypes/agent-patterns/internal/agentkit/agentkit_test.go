package agentkit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"strings"
	"sync"
	"testing"
)

var ctx = context.Background()

func addTool() Tool {
	return Tool{
		ToolDef: ToolDef{Name: "add", Description: "add two integers",
			Schema: Object(map[string]Schema{"a": Integer(""), "b": Integer("")}, "a", "b")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct{ A, B int }
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			return fmt.Sprint(in.A + in.B), nil
		},
	}
}

// The whole loop: ask, run the requested tool, send the result, finish.
func TestToolLoop(t *testing.T) {
	reg := NewRegistry(addTool())
	fake := NewFake(
		CallTools(NewCall("add", map[string]int{"a": 2, "b": 3})),
		func(req Request) (*Response, error) {
			return Say("sum is " + req.Messages[len(req.Messages)-1].ToolResults[0].Content)(req)
		},
	)
	var out bytes.Buffer
	b := NewBudget(Limits{})
	m := Traced(Limit(fake, b), NewTrace(&out))

	history := []Message{User("add 2 and 3")}
	var final string
	for final == "" {
		resp, err := m.Complete(ctx, Request{Messages: history, Tools: reg.Defs()})
		if err != nil {
			t.Fatal(err)
		}
		if err := resp.Err(); err != nil {
			t.Fatal(err)
		}
		history = append(history, resp.Message)
		if resp.StopReason != StopToolUse {
			final = resp.Message.Text
			break
		}
		history = append(history, Results(reg.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	if final != "sum is 5" {
		t.Fatalf("final = %q", final)
	}
	if calls, u := b.Used(); calls != 2 || u.Total() == 0 {
		t.Fatalf("budget: %d calls, %+v", calls, u)
	}
	if got := fake.Calls(); len(got) != 2 || len(got[0].Messages) != 1 || len(got[1].Messages) != 3 {
		t.Fatalf("recorded requests are wrong: %d", len(got))
	}
	if id := history[1].ToolCalls[0].ID; id != "call_1" || history[2].ToolResults[0].CallID != id {
		t.Fatalf("ids do not match: %q", id)
	}
	for _, want := range []string{"prompt  add 2 and 3", `call    add {"a":2,"b":3}`, "result  5", "model   sum is 5"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("trace lacks %q:\n%s", want, out.String())
		}
	}
}

func TestExecuteRejectsBadCalls(t *testing.T) {
	boom := Tool{ToolDef: ToolDef{Name: "boom", Schema: Object(nil)},
		Run: func(context.Context, json.RawMessage) (string, error) { panic("kaboom") }}
	big := Tool{ToolDef: ToolDef{Name: "big", Schema: Object(nil)},
		Run: func(context.Context, json.RawMessage) (string, error) { return strings.Repeat("é", maxResult), nil }}
	reg := NewRegistry(addTool(), boom, big)
	cases := []struct{ name, args, want string }{
		{"rm", `{}`, "unknown tool"},
		{"add", `{"a":1}`, "args.b is required"},
		{"add", `{"a":1,"b":"2"}`, "args.b must be of type integer"},
		{"add", `{"a":1,"b":2.5}`, "args.b must be of type integer"},
		{"add", `{"a":1,"b":2,"c":3}`, "not an allowed property"},
		{"add", `{"a":1,`, "not valid JSON"},
		{"add", `{"a":1,"b":2} {}`, "after the JSON"},
		{"add", `null`, "must be of type object"},
		{"boom", `{}`, "crashed: kaboom"},
	}
	for _, c := range cases {
		res := reg.Execute(ctx, ToolCall{ID: "x", Name: c.name, Args: json.RawMessage(c.args)})
		if !res.IsError || res.CallID != "x" || !strings.Contains(res.Content, c.want) {
			t.Errorf("%s %s: got %+v, want %q", c.name, c.args, res, c.want)
		}
	}
	res := reg.Execute(ctx, NewCall("big", `{}`))
	if len(res.Content) > maxResult+20 || !strings.HasSuffix(res.Content, "[truncated]") {
		t.Errorf("result not clipped: %d bytes", len(res.Content))
	}
	if sub := reg.Subset("add").Defs(); len(sub) != 1 || sub[0].Name != "add" {
		t.Errorf("subset = %v", sub)
	}
	if err := reg.Register(addTool()); err == nil {
		t.Error("duplicate accepted")
	}
}

func TestSchemaArrayEnum(t *testing.T) {
	s := Object(map[string]Schema{"tags": Array("", Enum("", "a", "b")), "ok": Boolean(""), "n": Number("")})
	if err := s.Validate([]byte(`{"tags":["a","b"],"ok":true,"n":1.5}`)); err != nil {
		t.Fatal(err)
	}
	if err := s.Validate([]byte(`{"tags":["a","z"]}`)); err == nil || !strings.Contains(err.Error(), "args.tags[1]") {
		t.Fatalf("err = %v", err)
	}
}

func TestBudgetStopsARunawayAgent(t *testing.T) {
	fake := NewFake().Default(CallTools(NewCall("add", `{"a":1,"b":1}`)))
	m := Limit(fake, NewBudget(Limits{MaxCalls: 3}))
	var err error
	n := 0
	for ; err == nil; n++ {
		_, err = m.Complete(ctx, Request{})
	}
	if !errors.Is(err, ErrBudget) || n != 4 || len(fake.Calls()) != 3 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	small := Limit(NewFake(Say("x"), Say("y")), NewBudget(Limits{MaxTokens: 1}))
	if _, err := small.Complete(ctx, Request{}); err != nil {
		t.Fatal(err)
	}
	if _, err := small.Complete(ctx, Request{}); !errors.Is(err, ErrBudget) {
		t.Fatalf("token limit: %v", err)
	}
}

func TestFakeConcurrentAgents(t *testing.T) {
	fake := NewFake()
	for i := range 20 {
		name := fmt.Sprint("w", i)
		fake.On(name, SayAndCall(name, NewCall("add", `{}`)))
	}
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			name := fmt.Sprint("w", i)
			resp, err := fake.Complete(ctx, Request{Agent: name})
			if err != nil || resp.Message.Text != name || resp.Message.ToolCalls[0].ID != "call_"+name+"_1" {
				t.Errorf("%s: %v %+v", name, err, resp)
			}
		})
	}
	wg.Wait()
	if _, err := fake.Complete(ctx, Request{Agent: "w0"}); !errors.Is(err, ErrScriptExhausted) {
		t.Fatalf("err = %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := fake.Complete(cancelled, Request{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}

func TestResponseErrAndAsk(t *testing.T) {
	for reason, want := range map[StopReason]error{
		StopRefusal: ErrRefusal, StopMaxTokens: ErrTruncated, StopContextExceeded: ErrTruncated, "new_thing": ErrBadStop,
	} {
		if _, err := Ask(ctx, NewFake(StopWith(reason, "partial")), "", "", "hi"); !errors.Is(err, want) {
			t.Errorf("%s: %v", reason, err)
		}
	}
	if s, err := Ask(ctx, NewFake(Say("ok")), "", "", "hi"); s != "ok" || err != nil {
		t.Fatal(s, err)
	}
}

func TestTraceSanitisesAndNilIsSilent(t *testing.T) {
	var out bytes.Buffer
	tr := NewTrace(&out)
	tr.Width = 10
	tr.Log("a", "model", "%s", "x\x1b[2J\r\nfake line that is long")
	if got := out.String(); strings.ContainsAny(got, "\x1b\r") || strings.Count(got, "\n") != 1 || !strings.HasSuffix(got, "...\n") {
		t.Fatalf("got %q", got)
	}
	var silent *Trace
	silent.Section("x")
	silent.Log("", "a", "b")
}

func TestSelect(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	o := AddFlags(fs)
	env := map[string]string{"ANTHROPIC_API_KEY": "test-key"}
	o.getenv = func(k string) string { return env[k] }
	fake := NewFake()
	if m, err := o.Select(fake); err != nil || m != Model(fake) {
		t.Fatal("a key alone must not go live")
	}
	if err := fs.Parse([]string{"-live"}); err != nil {
		t.Fatal(err)
	}
	m, err := o.Select(fake)
	if c, ok := m.(*Client); err != nil || !ok || c.Model() != DefaultModel || strings.Contains(fmt.Sprintf("%+v %#v", c, c), "test-key") {
		t.Fatalf("live client wrong or leaks key: %v", err)
	}
	env["AGENT_MODEL"] = "claude-haiku-5-5"
	if !strings.Contains(o.Banner(), "claude-haiku-5-5") {
		t.Error(o.Banner())
	}
	delete(env, "ANTHROPIC_API_KEY")
	if _, err := o.Select(fake); err == nil {
		t.Fatal("missing key accepted")
	}
}
