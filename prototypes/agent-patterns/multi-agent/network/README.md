# Network (peer to peer)

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/network
go test -race ./agent-patterns/multi-agent/network/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
   [frontend] <----> [backend]
        ^               ^
        |               |
        +--> [database] <+        any peer may message any other
              mailbox (FIFO, rejects repeats) delivers one message at a time
```

## When to use it

Use: Exploratory problems where who needs to talk to whom is not known in advance.

Avoid: Most production tasks. With no owner it is hard to predict cost, debug, or know when you are done.

Cost in model calls: At least 2 per delivered message here (tool call, then end of turn). The demo makes 10.

## Failure case and handling

"Thanks!" / "You are welcome!" forever. The mailbox refuses a repeated message, the network goes quiet and the run reports no answer. Exact-repeat detection is easy to evade with a reworded message, so the delivery limit, hop limit and budget are the real backstops.

## Code

```
network/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Mailbox`, `repository.Memory`, `service.Network`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [langgraph-swarm on PyPI](https://pypi.org/project/langgraph-swarm/)
- [Cemri et al., Why do multi-agent LLM systems fail?](https://arxiv.org/abs/2503.13657)

The closest documented relative is swarm-style handoff, where peers pass control to each other; this prototype differs in that peers send messages and none owns the conversation. No product documentation for exactly this mailbox design was checked. The MAST paper studies how multi-agent systems fail, including inter-agent misalignment and weak termination or verification.
