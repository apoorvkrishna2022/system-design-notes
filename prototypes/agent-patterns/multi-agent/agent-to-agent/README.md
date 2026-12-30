# Agent-to-agent protocol (A2A)

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/agent-to-agent
go test -race ./agent-patterns/multi-agent/agent-to-agent/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
client                                   server
  | GET /.well-known/agent-card.json  -->  |  who are you, where, which skills
  | SendMessage                       -->  |  SUBMITTED -> WORKING
  |                  <-- INPUT_REQUIRED    |  "Which city?"
  | SendMessage (same taskId)         -->  |  WORKING -> COMPLETED + artifact
  | GetTask / CancelTask              -->  |
```

## When to use it

Use: Agents owned by different teams or vendors that must cooperate without sharing prompts, tools or memory.

Avoid: Agents inside one program: a function call is simpler.

Cost in model calls: The protocol itself costs nothing; the calls are whatever each side makes. The demo makes 4.

## Failure case and handling

Messaging a finished task, an unknown task, an unknown method and cancelling a completed task each return a JSON-RPC error. A card that points to a different host is refused. Implemented: a subset of A2A 1.0 over JSON-RPC (card, SendMessage, GetTask, CancelTask, text parts). Not implemented: streaming, push notifications, authentication, extensions, HTTP+JSON and gRPC bindings. It was tested only against itself, not against another A2A implementation.

## Code

```
agent-to-agent/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/transport/   JSON-RPC over HTTP, server and client
  internal/demo/        scripted scenarios
```

The demo listens on a loopback port picked by the OS and closes it when it ends. Dependency direction: transport -> service -> repository -> domain.

Start reading at `repository.Tasks`, `service.Remote`, `transport`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [A2A protocol specification 1.0](https://a2a-protocol.org/latest/specification/)
- [A2A: agent discovery](https://a2a-protocol.org/latest/topics/agent-discovery/)
