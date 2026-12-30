package agentkit

// The live client is tested only against a local fake server. No real API, no
// real key.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type canned struct {
	status  int
	body    string
	headers map[string]string
}

type recorded struct {
	header http.Header
	body   map[string]any
}

func server(t *testing.T, replies ...canned) (*Client, *[]recorded, *[]time.Duration) {
	t.Helper()
	var got []recorded
	var waits []time.Duration
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		data, _ := io.ReadAll(r.Body)
		rec := recorded{header: r.Header.Clone()}
		if err := json.Unmarshal(data, &rec.body); err != nil {
			t.Errorf("bad body: %v", err)
		}
		c := replies[min(len(got), len(replies)-1)]
		got = append(got, rec)
		for k, v := range c.headers {
			w.Header().Set(k, v)
		}
		w.WriteHeader(c.status)
		io.WriteString(w, c.body)
	}))
	t.Cleanup(srv.Close)
	cl := NewClient(Config{APIKey: "test-key", BaseURL: srv.URL})
	cl.sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }
	return cl, &got, &waits
}

const toolReply = `{"model":"claude-fable-5-2","stop_reason":"tool_use",
 "content":[{"type":"thinking","thinking":"","signature":"sig"},
  {"type":"text","text":"Adding."},
  {"type":"tool_use","id":"toolu_1","name":"add","input":{"a":2,"b":3}}],
 "usage":{"input_tokens":10,"output_tokens":20,"cache_read_input_tokens":5}}`

const endReply = `{"model":"claude-fable-5-2","stop_reason":"end_turn","content":[{"type":"text","text":"5"}],"usage":{}}`

func js(v any) string { b, _ := json.Marshal(v); return string(b) }

func TestClientRoundTrip(t *testing.T) {
	c, got, _ := server(t, canned{status: 200, body: toolReply}, canned{status: 200, body: endReply})
	reg := NewRegistry(addTool())
	history := []Message{User("add")}
	resp, err := c.Complete(ctx, Request{Agent: "secret-label", System: "be brief", Messages: history, Tools: reg.Defs(), Effort: "low"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Err() != nil || resp.Message.Text != "Adding." || resp.Usage.Total() != 35 ||
		len(resp.Message.ToolCalls) != 1 || resp.Message.ToolCalls[0].ID != "toolu_1" {
		t.Fatalf("resp = %+v", resp)
	}
	history = append(history, resp.Message, Results(reg.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	if resp, err = c.Complete(ctx, Request{Messages: history, Tools: reg.Defs()}); err != nil || resp.Message.Text != "5" {
		t.Fatal(resp, err)
	}

	first := (*got)[0]
	for k, want := range map[string]string{
		"x-api-key": "test-key", "anthropic-version": apiVersion,
		"anthropic-beta": betaFallback + "," + betaBinding, "content-type": "application/json",
	} {
		if first.header.Get(k) != want {
			t.Errorf("header %s = %q", k, first.header.Get(k))
		}
	}
	b := first.body
	if b["model"] != DefaultModel || b["max_tokens"] != 16000.0 || b["system"] != "be brief" || b["fallbacks"] != "default" {
		t.Errorf("body = %s", js(b))
	}
	if js(b["output_config"]) != `{"effort":"low"}` || !strings.Contains(js(b["thinking"]), "drop_block") {
		t.Errorf("body = %s", js(b))
	}
	if !strings.Contains(js(b["tools"]), `"input_schema":{"additionalProperties":false`) || strings.Contains(js(b), "secret-label") {
		t.Errorf("body = %s", js(b))
	}
	msgs := (*got)[1].body["messages"].([]any)
	// The assistant turn, thinking block included, is replayed unchanged.
	if !strings.Contains(js(msgs[1]), `"signature":"sig"`) {
		t.Errorf("assistant turn = %s", js(msgs[1]))
	}
	if want := `{"content":[{"content":"5","tool_use_id":"toolu_1","type":"tool_result"}],"role":"user"}`; js(msgs[2]) != want {
		t.Errorf("result turn = %s", js(msgs[2]))
	}
}

func TestClientEncodesHandWrittenHistoryForOlderModel(t *testing.T) {
	c, got, _ := server(t, canned{status: 200, body: endReply})
	c.cfg.Model = "claude-haiku-4-5"
	turn := Message{Role: RoleAssistant, ToolCalls: []ToolCall{NewCall("add", `{bad`)}}
	if _, err := c.Complete(ctx, Request{Messages: []Message{User("q"), turn, User("again")}, MaxTokens: 50}); err != nil {
		t.Fatal(err)
	}
	r := (*got)[0]
	if r.header.Get("anthropic-beta") != "" || r.body["thinking"] != nil || r.body["fallbacks"] != nil || r.body["max_tokens"] != 50.0 {
		t.Errorf("older model got newer fields: %s", js(r.body))
	}
	if !strings.Contains(js(r.body["messages"]), `"input":{}`) {
		t.Errorf("bad args not replaced: %s", js(r.body["messages"]))
	}
	if _, err := c.Complete(ctx, Request{Messages: []Message{{Role: RoleUser}}}); err == nil {
		t.Error("empty message accepted")
	}
}

func TestClientRefusalAndTruncation(t *testing.T) {
	c, _, _ := server(t,
		canned{status: 200, body: `{"stop_reason":"refusal","stop_details":{"category":"cyber"},"content":[{"type":"text","text":"partial"}]}`},
		canned{status: 200, body: `{"stop_reason":"max_tokens","content":[{"type":"text","text":"cut"}]}`})
	r, err := c.Complete(ctx, Request{Messages: []Message{User("x")}})
	if err != nil || !errors.Is(r.Err(), ErrRefusal) || r.RefusalCategory != "cyber" || r.Message.Text != "" || r.Message.Raw != nil {
		t.Fatalf("refusal: %+v %v", r, err)
	}
	r, err = c.Complete(ctx, Request{Messages: []Message{User("x")}})
	if err != nil || !errors.Is(r.Err(), ErrTruncated) {
		t.Fatalf("truncated: %+v %v", r, err)
	}
}

func TestClientRetries(t *testing.T) {
	overloaded := canned{status: 529, body: `{"type":"error","error":{"type":"overloaded_error","message":"busy"}}`}
	limited := canned{status: 429, body: `{}`, headers: map[string]string{"retry-after": "2"}}
	ok := canned{status: 200, body: endReply}
	req := Request{Messages: []Message{User("x")}}

	c, got, waits := server(t, limited, overloaded, ok)
	if _, err := c.Complete(ctx, req); err != nil || len(*got) != 3 || (*waits)[0] != 2*time.Second || (*waits)[1] > time.Second {
		t.Fatal(err, len(*got), *waits)
	}

	c, got, _ = server(t, overloaded)
	var apiErr *APIError
	if _, err := c.Complete(ctx, req); !errors.As(err, &apiErr) || apiErr.Type != "overloaded_error" || len(*got) != 3 {
		t.Fatal(err, len(*got))
	}

	for _, final := range []canned{
		{status: 400, body: `{"error":{"type":"invalid_request_error","message":"no"}}`},
		{status: 500, body: `oops`, headers: map[string]string{"x-should-retry": "false"}},
		{status: 429, body: `{}`, headers: map[string]string{"retry-after": "3600"}},
		{status: 302, headers: map[string]string{"location": "http://127.0.0.1:1/"}},
		{status: 200, body: `not json`},
	} {
		c, got, _ = server(t, final)
		if _, err := c.Complete(ctx, req); err == nil || len(*got) != 1 {
			t.Errorf("status %d: err=%v attempts=%d", final.status, err, len(*got))
		}
	}
}

func TestClientTimeoutAndCancel(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	req := Request{Messages: []Message{User("x")}}

	c := NewClient(Config{APIKey: "k", BaseURL: srv.URL, Timeout: 50 * time.Millisecond, MaxRetries: -1})
	if _, err := c.Complete(ctx, req); err == nil {
		t.Fatal("no timeout")
	}
	short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	c = NewClient(Config{APIKey: "k", BaseURL: srv.URL})
	if _, err := c.Complete(short, req); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
