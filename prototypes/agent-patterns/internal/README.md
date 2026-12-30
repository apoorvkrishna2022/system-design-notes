# agentkit: shared core of the agent-pattern prototypes

Import `prototypes/agent-patterns/internal/agentkit` (conventionally as `kit`). Standard library only. It holds no agent logic: each pattern writes its own control flow.

| File | What it teaches / provides |
|---|---|
| `agentkit/model.go` | `Model` interface, messages, tool calls, stop reasons, usage |
| `agentkit/fake.go` | scripted, concurrency-safe fake model |
| `agentkit/anthropic.go` | Messages API over `net/http`: wire format, retries, timeouts |
| `agentkit/tools.go`, `schema.go` | tool allow-list and argument validation |
| `agentkit/budget.go` | call and token limits |
| `agentkit/trace.go` | printed trace, terminal-safe |
| `agentkit/options.go` | `-live` / `-model` selection |

## Example

The smallest complete agent (compiled and checked by `go test`, see `agentkit/example_test.go`):

```go
// The smallest complete agent. README.md shows the same code.
func Example() {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError) // a main uses flag.CommandLine
	opts := kit.AddFlags(fs)
	fs.Parse(nil)

	weather := kit.Tool{
		ToolDef: kit.ToolDef{
			Name:        "weather",
			Description: "Current weather for a city.",
			Schema:      kit.Object(map[string]kit.Schema{"city": kit.String("city name")}, "city"),
		},
		Run: func(_ context.Context, args json.RawMessage) (string, error) {
			var in struct{ City string }
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			return "18C and dry in " + in.City, nil
		},
	}
	reg := kit.NewRegistry(weather)

	fake := kit.NewFake(
		kit.CallTools(kit.NewCall("weather", map[string]any{"town": "Pune"})), // wrong argument
		kit.CallTools(kit.NewCall("weather", map[string]any{"city": "Pune"})), // corrected
		func(req kit.Request) (*kit.Response, error) { // quote the real result
			return kit.Say("Report: " + req.Messages[len(req.Messages)-1].ToolResults[0].Content)(req)
		},
	)
	live, err := opts.Select(fake)
	if err != nil {
		fmt.Println(err)
		return
	}
	trace := kit.NewTrace(os.Stdout) // tests pass io.Discard or a nil *Trace
	budget := kit.NewBudget(kit.Limits{MaxCalls: 6})
	model := kit.Traced(kit.Limit(live, budget), trace)

	ctx := context.Background()
	history := []kit.Message{kit.User("Weather in Pune?")}
	for { // bounded by the budget
		resp, err := model.Complete(ctx, kit.Request{System: "Be brief.", Messages: history, Tools: reg.Defs()})
		if err == nil {
			err = resp.Err() // refusal or truncation: run nothing
		}
		if err != nil {
			fmt.Fprintln(io.Discard, err)
			return
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			break
		}
		history = append(history, kit.Results(reg.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	// Output:
	// prompt  Weather in Pune?
	// call    weather {"town":"Pune"}
	// error   invalid arguments for weather: args.city is required
	// call    weather {"city":"Pune"}
	// result  18C and dry in Pune
	// model   Report: 18C and dry in Pune
}
```

## Rules for pattern code

- The fake's replies are written in advance. It shows control flow, not intelligence; print `opts.Banner()` so a reader knows which model ran. Compute results from real tool output (use a `Step` func), never hard-code them into a script.
- Check `resp.Err()` before reading text or running tools.
- Append `resp.Message` to the history unchanged. If you edit an assistant turn, set `Raw = nil`. When trimming history, never separate a tool call from its result.
- One `Budget` per run, shared by all agents, and wrap the model with `Limit`. Loops that do not call the model need their own limit (or `budget.Spend()` per step).
- Concurrent agents: give each a distinct `Request.Agent` and script it with `fake.On(name, ...)`.
- Tool arguments and results are untrusted. The registry checks shape only; `Run` must check ranges, paths and permissions, and honour `ctx`.

## Live mode

`-live` plus `ANTHROPIC_API_KEY`; a key alone never triggers a paid call. Model: `-model`, else `AGENT_MODEL`, else `claude-fable-5-2` (the most capable, and the most expensive: $8 / $40 per million input / output tokens when checked; `claude-opus-5-6`, `claude-sonnet-5-6` and `claude-haiku-5-5` are cheaper). Fable 5.2 also needs 30-day data retention on the organisation.

The client is non-streaming (`max_tokens` default 16000, 10 minute timeout, 2 retries on 408/409/429/5xx and connection errors, honouring `retry-after` and `x-should-retry`). For newer models it asks for server-side refusal fallbacks and for stale thinking blocks to be dropped instead of failing the request, since several patterns rewrite history. It is tested only against a local `httptest` server; it has not been run against the real API.

Not included: streaming, prompt-cache controls, images, server tools, structured-output mode, forced tool choice (the newest models reject it), and per-model token prices.

Docs used: [models](https://platform.claude.com/docs/en/models/overview), [errors and retries](https://platform.claude.com/docs/en/api/errors), [stop reasons](https://platform.claude.com/docs/en/build-with-claude/handling-stop-reasons), [prefix checks on thinking blocks](https://platform.claude.com/docs/en/build-with-claude/preserved-thinking/prefix-checks), [fallback models](https://platform.claude.com/docs/en/build-with-claude/refusals-and-fallback/reference/fallback-models).
