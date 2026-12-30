# Agents as tools

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/agents-as-tools
go test -race ./agent-patterns/multi-agent/agents-as-tools/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
[manager] --ask_orders(request)--> [orders]  (fresh context, get_order only)
    |     <------- text result ------
    |---- ask_policy(request) ----> [policy]  (fresh context, get_policy only)
    v
  answer (the manager never gives up control)
```

## When to use it

Use: A manager should own the conversation and the final answer, and sub-tasks can be stated in a sentence or two. Good for keeping noisy tool output out of the main context.

Avoid: The specialist needs the full conversation (use a handoff), or the task is one tool call.

Cost in model calls: At least 2 calls per specialist use (more if it uses tools) plus the manager's. The demo makes 9.

## Failure case and handling

The manager asks "Can they return it?". The specialist sees only that string and cannot know what "it" is, so the manager has to brief it properly. Specialists get no ask_ tools, so they cannot recurse, and a truncated sub-agent reply becomes an error result, not a fact.

## Code

```
agents-as-tools/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Orders`, `repository.Policies`, `service.AsTool`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [OpenAI: orchestration and handoffs](https://developers.openai.com/api/docs/guides/agents/orchestration)
- [Anthropic: How we built our multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system)
