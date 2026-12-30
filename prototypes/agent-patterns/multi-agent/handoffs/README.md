# Swarm / handoffs

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/handoffs
go test -race ./agent-patterns/multi-agent/handoffs/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
user --> [triage] --transfer_to_billing--> [billing] <--transfer--> [tech]
                                              |
              the same history moves; only prompt and tools change
              session.Active remembers who owns the next user turn
```

## When to use it

Use: Conversations where the right specialist is discovered as you go and should then talk to the user directly.

Avoid: You need one voice that combines several specialists (use agents-as-tools), or a predictable path.

Cost in model calls: One call per agent step. A handoff costs one extra call. The whole history is re-sent to each new owner.

## Failure case and handling

Billing and tech bounce the user back and forth. A per-turn hop limit and a two-visit limit escalate to a human, and the session stays escalated. A transfer to an agent not on the allow-list is an error result.

## Code

```
handoffs/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Sessions`, `service.Swarm`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [OpenAI Agents SDK: handoffs](https://openai.github.io/openai-agents-python/handoffs)
- [langgraph-swarm on PyPI](https://pypi.org/project/langgraph-swarm/)
- [OpenAI Swarm README (replaced by the Agents SDK)](https://raw.githubusercontent.com/openai/swarm/HEAD/README.md)
