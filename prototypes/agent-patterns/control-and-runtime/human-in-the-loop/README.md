# Human-in-the-loop approval

The agent proposes; a person disposes. Risky calls are saved, the process can exit, and work resumes after a decision.

The default run uses a **scripted fake model** (replies written in advance); policy, storage and ledger are real code.

```
go run ./agent-patterns/control-and-runtime/human-in-the-loop
```

```
 model -> tool call -> policy --safe--------------------> run tool -> model
                          \--risky--> save run (pending) ... person: approve / edit / reject
                                                               Resume: pending->executed, then run
```

```
main.go                 wiring + scenarios (ledger, policy)
internal/domain         Run, Decision, Digest, errors          (imports no layer)
internal/repository     Runs interface; Memory and File        -> domain
internal/service        agent loop, Decide, Resume             -> repository interface, domain
```

What protects the money: the policy is code; approval is bound to a hash of the exact arguments; a version check lets only one resume win; a rejection goes back to the model as a tool result.

Trade-off: `Resume` marks the run executed *before* running the tool, so it can never pay twice but a crash in between pays zero times. Compare `../durable-execution`.

**Use it** for irreversible or costly actions. **Do not** ask for approval on everything: people start approving without reading.

**Cost:** same model calls as a plain loop; the cost is human latency.

**Real products:** [LangGraph interrupts](https://docs.langchain.com/oss/python/langgraph/human-in-the-loop) pause a graph on a checkpoint; the [MCP tools spec](https://modelcontextprotocol.io/specification/2026-07-28/server/tools) says there SHOULD be a human able to deny tool calls.
