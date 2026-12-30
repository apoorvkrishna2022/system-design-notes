# Control and runtime patterns

The code around the model: what may run, what happens when it fails, and how a run survives.

All demos are offline by default and use a **scripted fake model**, so they show control flow, not model intelligence. Run from `prototypes/`:

```
go run  ./agent-patterns/control-and-runtime/<name>
go test -race ./agent-patterns/control-and-runtime/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money; replies then differ from the scripted scenarios, and live mode has not been run.

Suggested reading order:

| # | Pattern | Question it answers | Guarantee comes from | Extra model calls |
|---|---|---|---|---|
| 1 | [tool-use](tool-use/) | How does a model act? | allow-list, argument checks | 1 per round |
| 2 | [structured-output](structured-output/) | How does code consume a reply? | schema + business rules | 1 per repair |
| 3 | [guardrails](guardrails/) | What must never go in or out? | filters around the call | retries only |
| 4 | [prompt-injection-dual-llm](prompt-injection-dual-llm/) | What if the data gives orders? | separation + provenance | planner + 1 per extraction |
| 5 | [human-in-the-loop](human-in-the-loop/) | Who authorises risky actions? | saved state, bound approval | none |
| 6 | [state-machine-graph](state-machine-graph/) | Which steps are possible? | declared edges, step limit | 1 per model node |
| 7 | [durable-execution](durable-execution/) | What if the process dies? | journal replay, idempotency keys | none |
| 8 | [event-driven-ambient](event-driven-ambient/) | What if nobody is chatting? | dedup, limits, inbox | 1 per relevant event |
| 9 | [code-as-action](code-as-action/) | Too many round trips? | tiny sandboxed interpreter | fewer |
| 10 | [mcp-stdio](mcp-stdio/) | How are tools shared? | protocol + host allow-list | none |
| 11 | [fallback-routing](fallback-routing/) | Which model, and if it is down? | verifier, circuit breaker | on escalation |
| 12 | [progressive-loading](progressive-loading/) | Too much in the prompt? | load on demand | load/search turns |

Related pairs: 5 pauses at-most-once, 7 retries at-least-once; 3 filters text while 4 limits what text can cause; 10 and 12 are about where tools live and when the model sees them.

Layout: patterns that store something (5, 7, 8, 12) separate it behind a repository interface under `internal/`; the rest are a few files split by concept, because extra layers would only pass calls through. All use the shared `agent-patterns/internal/agentkit`.

Not covered here: single-agent reasoning, multi-agent, memory, retrieval and evaluation patterns belong to other groups. Streaming, computer use and remote (HTTP) MCP are not prototyped.
